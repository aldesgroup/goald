// ------------------------------------------------------------------------------------------------
// This is about handling HTTP requests
// ------------------------------------------------------------------------------------------------
package goald

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/hstatus"
	r "github.com/julienschmidt/httprouter"
)

// ------------------------------------------------------------------------------------------------
// Serving the REST endpoints
// ------------------------------------------------------------------------------------------------

// TODO handle patching BOs with safeguards, like authorizing a limited list of fields (on the model for instance)

func (thisServer *server) ServeEndpoint(ep iEndpoint, w http.ResponseWriter, req *http.Request, params r.Params) {

	var reqCtx *httpRequestContext

	// Protecting against panics
	// recovering from an error happening in THIS routine while calling the operation;
	// THIS DOES NOT RECOVER what can happen in any sub-routine
	defer func() {
		// TODO limit this
		if err := recover(); err != nil {
			// unique ref
			errorReference := core.RandomString(8)

			// logging some details
			reqBody := ""
			if len(reqCtx.inputBodyBytes) > 0 {
				reqBody = " with body: " + string(reqCtx.inputBodyBytes)
			}
			thisServer.Error(false, fmt.Sprintf("Internal error n°%s = '%v', while calling '%s'%s. Stack: %s", errorReference, err, req.RequestURI, reqBody, string(debug.Stack())))

			// responding to the client
			reqCtx.write(&response{
				statusObj: hstatus.InternalServerError,
				Message:   fmt.Sprintf("Internal error n°%s", errorReference),
			}, w)
		}
	}()

	// TODO requestHandler pool
	// TODO defer : requestHandler release

	// TODO sync.Pool
	reqNum := thisServer.reqCount.Add(1)
	reqCtx = &httpRequestContext{
		server: thisServer,
		reqNum: reqNum,
		ILogger: thisServer.ILogger.WithPrefix(
			fmt.Sprintf("%s|%06d", thisServer.instance, reqNum),
		),
		start: time.Now(),
	}

	reqCtx.serve(ep, w, req, params)
}

// ------------------------------------------------------------------------------------------------
// Serving the REST endpoints
// ------------------------------------------------------------------------------------------------

// the type of response returned by all our REST endpoints
type response struct {
	Object         any          `json:"object,omitempty"`
	ObjectList     any          `json:"objectList,omitempty"`
	ObjectListSize int          `json:"objectListSize,omitempty"`
	statusObj      hstatus.Code `json:"-"`
	StatusCode     int          `json:"statusCode"`
	Status         string       `json:"status"`
	Message        string       `json:"message"`
	Version        string       `json:"version"`
}

func errResp(status hstatus.Code, msg string, args ...any) *response {
	return &response{
		statusObj:  status,
		StatusCode: status.Val(),
		Status:     status.String(),
		Message:    fmt.Sprintf(msg, args...),
	}
}

// main HTTP SERVING functiont.De
func (thisReqCtx *httpRequestContext) serve(ep iEndpoint, w http.ResponseWriter, req *http.Request, params r.Params) {
	// logging
	thisReqCtx.Info(fmt.Sprintf("Serving %s (%s)", ep.getPathAsString(), ep.getLabel())) // TODO change

	// initialising the web context that's going to be passed to the applicative handler
	var targetRefOrIDs []string
	for _, idProp := range ep.getIDProps() {
		targetRefOrIDs = append(targetRefOrIDs, params.ByName(idProp.GetName()))
	}

	// prepping the context that's going to contain all the input data
	// + some of the current endpoint's config
	webCtx := newWebContext(thisReqCtx, ep, targetRefOrIDs)

	// prepping the response
	resp := &response{Version: thisReqCtx.server.config.base().Version}

	// declared upfront so the auth check below can jump straight to "End" without it coming into scope later
	var input any

	// checking auth, unless this endpoint was explicitly marked as public (e.g. a login endpoint);
	// authenticateRequest() itself is a no-op (nil, nil) as long as no auth provider is configured,
	// so this stays entirely backward-compatible for servers that haven't opted into authentication
	if !ep.isPublic() {
		// the request is not public, so we need to authenticate it
		claims, errAuth := thisReqCtx.server.authenticateRequest(req)
		if errAuth != nil {
			resp.statusObj = hstatus.Unauthorized
			resp.Message = errAuth.Error()

			goto End
		}

		// resolving the principal (user, ...) from the authenticated claims
		principal, errPrincipal := webCtx.getPrincipalFromClaims(claims, thisReqCtx.server.config.base().Admins)
		if errPrincipal != nil {
			resp.statusObj = hstatus.InternalServerError
			resp.Message = errPrincipal.Error()

			goto End
		}

		// checking if the principal is allowed to access the system
		if errCheck := webCtx.checkPrincipalAllowed(principal, ep); errCheck != nil {
			resp.statusObj = core.IfThenElse(errCheck.IsTechnical(), hstatus.InternalServerError, hstatus.Unauthorized)
			resp.Message = errCheck.Error()

			goto End
		}

		// setting the current principal in the web context
		webCtx.currentPrincipal = principal

		// we prolly have made some use of the boCache so far, let's make sure it is clean for the subsequent operations
		webCtx.GetBloContext().wipeBObjCache()
	}

	// checking the input
	if ep.hasBodyOrParamsInput() {
		var inputErr error
		if ep.isBodyInputRequired() {
			if input, inputErr = retrieveInputData(req, webCtx, ep); inputErr != nil {
				resp.statusObj = hstatus.BadRequest
				resp.Message = fmt.Sprintf("Bad input in request body (%s)", inputErr)

				goto End
			}
		} else {
			if input, inputErr = retrieveURLParams(req, webCtx, ep); inputErr != nil {
				resp.statusObj = hstatus.BadRequest
				resp.Message = fmt.Sprintf("Bad URL params (%s)", inputErr)

				goto End
			}
		}
	}

	// TODO do better - some "logging"
	// TODO only do this in verbose mode!
	if len(webCtx.inputBodyBytes) > 0 {
		if trimTo := ep.trimBodyLoggingTo(); trimTo > 0 && len(webCtx.inputBodyBytes) > trimTo {
			thisReqCtx.Debug(fmt.Sprintf("Body: %s [...]", string(webCtx.inputBodyBytes)[:trimTo]))
		} else {
			thisReqCtx.Debug(fmt.Sprintf("Body: %s", string(webCtx.inputBodyBytes)))
		}
	}

	// calling the endpoint's handler, which depends on its type
	if ep.hasBodyOrParamsInput() {
		if ep.isMultipleOutput() {
			if ep.isMultipleInput() {
				resp.ObjectList, resp.statusObj, resp.Message = ep.returnManyForMany(webCtx, input)
			} else {
				resp.ObjectList, resp.statusObj, resp.Message = ep.returnManyForOne(webCtx, input)
			}
		} else {
			if ep.isMultipleInput() {
				resp.Object, resp.statusObj, resp.Message = ep.returnOneForMany(webCtx, input)
			} else {
				resp.Object, resp.statusObj, resp.Message = ep.returnOneForOne(webCtx, input)
			}
		}
	} else {
		if ep.isMultipleOutput() {
			resp.ObjectList, resp.statusObj, resp.Message = ep.returnMany(webCtx)
		} else {
			resp.Object, resp.statusObj, resp.Message = ep.returnOne(webCtx)
		}
	}

	// setting the size of the returned list, if any
	if resp.ObjectList != nil {
		resp.ObjectListSize = ep.getOutputListLen(resp.ObjectList)
	}

End:
	// writing out the response
	thisReqCtx.write(resp, w)
}

// ------------------------------------------------------------------------------------------------
// Utils
// ------------------------------------------------------------------------------------------------

// writing out any response as JSON
func (thisReqCtx *httpRequestContext) write(resp *response, w http.ResponseWriter) {
	// setting headers must be the first thing done before writing anything
	// otherwise it is not taken into account.
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// serialising the status
	resp.StatusCode = resp.statusObj.Val()
	resp.Status = resp.statusObj.String()

	// JSON-marshaling of the response
	jsonBytes, errMrsh := json.MarshalIndent(resp, "", "\t")
	if errMrsh != nil {
		resp = errResp(hstatus.InternalServerError, "Could not unmarshal the response: %s", errMrsh)
		jsonBytes, _ = json.MarshalIndent(resp, "", "\t")
	}

	// bit of logging
	if resp.statusObj.Val() > hstatus.BadRequest.Val() {
		thisReqCtx.Error(false, strconv.Itoa(resp.statusObj.Val())+": "+resp.Message+", in "+time.Since(thisReqCtx.start).String())
	} else {
		thisReqCtx.Info(strconv.Itoa(resp.statusObj.Val()) + ": " + resp.Message + ", in " + time.Since(thisReqCtx.start).String())
	}

	// writing the header before the body to avoid default HTTP code
	w.WriteHeader(resp.StatusCode)

	// actual writing out of the response
	if _, errWrite := w.Write(jsonBytes); errWrite != nil {
		// TODO change logging, make he request context a logger
		thisReqCtx.server.Error(true, fmt.Sprintf("Error while writing out the JSON response: %s", errWrite))
	}
}

// parsing the request's body to return the business object - or list of BOs - expected as input
func retrieveInputData(request *http.Request, webContext *webContextImpl, ep iEndpoint) (any, Error) {
	// Handling unreadable body
	inputBodyBytes, readErr := io.ReadAll(request.Body)
	if readErr != nil {
		return nil, TechErrorC(readErr, "Could not read request body!")
	}

	// Handling empty body
	if len(inputBodyBytes) == 0 {
		return nil, FuncError("Request body is empty")
	}

	// keeping track of the raw body
	webContext.inputBodyBytes = inputBodyBytes

	if ep.isMultipleInput() {
		// Handling array of bObj input: []*package.BObj, resolving each element's own relationships too
		bObjSlice, jsonErr := unmarshalBObjSlice(inputBodyBytes, ep.getInputOrParamsModel())
		if jsonErr != nil {
			return nil, TechErrorC(jsonErr, "Could not unmarshall the JSON object array!")
		}

		return bObjSlice, nil

	} else {
		// Handling single bObj input: *package.BObj
		bObj := ep.getInputOrParamsModel().NewObject()

		if jsonErr := unmarshalBObj(inputBodyBytes, bObj); jsonErr != nil {
			return nil, NewErrorC(jsonErr, "Could not unmarshall the JSON object!")
		}

		return bObj, nil
	}
}

// parsing the request's URL to build the expected SearchParamValues object
func retrieveURLParams(request *http.Request, _ *webContextImpl, ep iEndpoint) (any, Error) {
	// new SearchParamValues object
	urlParams := ep.getInputOrParamsModel().NewObject().(ISearchParamValues)

	// transferring the URL param values from the URL to the object
	for _, field := range urlParams.getModel(urlParams).getFields() {
		valueToSet := request.URL.Query().Get(field.GetName())
		if valueToSet == "" {
			valueToSet = field.getDefaultValue()
		}
		urlParams.SetValueAsString(field.GetName(), valueToSet)
	}

	return urlParams, nil
}
