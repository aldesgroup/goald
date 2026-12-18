// ------------------------------------------------------------------------------------------------
// Here is provided a general way of doing HTTP request to external data providers
// ------------------------------------------------------------------------------------------------
package goald

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/aldesgroup/goald/v2/features/hstatus"
	"github.com/aldesgroup/goald/v2/features/logging"
)

// interface & general methods
type IOutgoingHttpRequest interface {
	WithData(dataObj any) IOutgoingHttpRequest
	WithTimeout(timeout time.Duration) IOutgoingHttpRequest
	WithBasicAuth(user, pass string) IOutgoingHttpRequest
	WithHeader(key, value string) IOutgoingHttpRequest
}

func newHttpReq(method string, url string, failOnBadStatusCode bool) *outgoingHttpRequest {
	return &outgoingHttpRequest{method: method, url: url, headers: map[string]string{}, failOnBadStatusCode: failOnBadStatusCode}
}

func HttpPost(url string, failOnBadStatusCode bool) *outgoingHttpRequest {
	return newHttpReq(http.MethodPost, url, failOnBadStatusCode)
}

func HttpGet(url string, failOnBadStatusCode bool) *outgoingHttpRequest {
	return newHttpReq(http.MethodGet, url, failOnBadStatusCode)
}

func HttpPut(url string, failOnBadStatusCode bool) *outgoingHttpRequest {
	return newHttpReq(http.MethodPut, url, failOnBadStatusCode)
}

// implementation
type outgoingHttpRequest struct {
	method              string
	url                 string
	dataObj             any
	timeout             time.Duration
	user                string
	pass                string
	headers             map[string]string
	failOnBadStatusCode bool
}

func (thisReq *outgoingHttpRequest) WithData(dataObj any) *outgoingHttpRequest {
	thisReq.dataObj = dataObj
	return thisReq
}

func (thisReq *outgoingHttpRequest) WithTimeout(timeout time.Duration) *outgoingHttpRequest {
	thisReq.timeout = timeout
	return thisReq
}

func (thisReq *outgoingHttpRequest) WithBasicAuth(user, pass string) *outgoingHttpRequest {
	thisReq.user = user
	thisReq.pass = pass
	return thisReq
}

func (thisReq *outgoingHttpRequest) WithHeader(key, value string) *outgoingHttpRequest {
	thisReq.headers[key] = value
	return thisReq
}

// Runs a prepared Rest HTTP request to an external service, and fills the given object with the response body
func (thisReq *outgoingHttpRequest) GetResponseAs[ResponseType any](logger logging.ILogger, responseObj *ResponseType) (*ResponseType, hstatus.Code, Error) {
	// the object that's maybe being sent in the request body
	var dataBuffer io.Reader // an interface, to avoid passing a typed nil *bytes.Buffer to http.NewRequest
	if thisReq.dataObj != nil {
		dataBytes, errMarsh := json.Marshal(thisReq.dataObj)
		if errMarsh != nil {
			return nil, hstatus.InternalServerError, TechErrorC(errMarsh, "Could not marshall the Aldes cloud request")
		}
		dataBuffer = bytes.NewBuffer(dataBytes)

		// a bit of logging
		if logger.IsVerbose() {
			prettyJson, _ := json.MarshalIndent(thisReq.dataObj, "", "	")
			logger.Debug(fmt.Sprintf("Sending this data: %s", string(prettyJson)))
		}
	}

	// initialising an HTTP request to send to the service
	httpRequest, errReq := http.NewRequest(thisReq.method, thisReq.url, dataBuffer)
	if errReq != nil {
		return nil, hstatus.InternalServerError, TechErrorC(errReq, "issue while initialising a request")
	}

	// initialising the connection
	client := &http.Client{Timeout: thisReq.timeout}

	// adding basic authentication if required
	if thisReq.user != "" {
		httpRequest.SetBasicAuth(thisReq.user, thisReq.pass)
	}

	// adding headers
	for key, value := range thisReq.headers {
		httpRequest.Header.Add(key, value)
	}

	// processing the request by calling the remote URL using our client (and timing it)
	logger.Debug(fmt.Sprintf("HTTP call: %s %s", thisReq.method, thisReq.url))
	resp, errResponse := client.Do(httpRequest)
	if errResponse != nil {
		return nil, hstatus.InternalServerError, TechErrorC(errResponse, "Error while HTTP calling")
	}

	// very important to prevent leaks !
	// cf. https://husobee.github.io/golang/memory/leak/2016/02/11/go-mem-leak.html
	// has to be done right before the read, since before that the body is nil
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			logger.Error(false, fmt.Sprintf("error while closing the response body: %s", errClose.Error()))
		}
	}()

	// reading the response body
	respBody, errRead := io.ReadAll(resp.Body)
	if errRead != nil {
		return nil, hstatus.InternalServerError, TechErrorC(errRead, "Error while reading the response body")
	}

	// a bit of logging
	if logger.IsVerbose() {
		logger.Debug(fmt.Sprintf("Got this data: %s", string(respBody)))
	}

	// reading the response status - should we fail on a bad status code, we don't even need to read the body
	status := resp.StatusCode
	if resp.StatusCode >= 400 && thisReq.failOnBadStatusCode {
		return nil, hstatus.For(status), TechError("External service (%s) responded with a %d status code", thisReq.url, status)
	}

	// unmarshalling the response
	if errJSON := json.Unmarshal(respBody, responseObj); errJSON != nil {
		return nil, hstatus.InternalServerError, TechErrorC(errJSON, "Could not unmarshal response body")
	}

	// returning the response as a concrete object
	return responseObj, hstatus.For(status), nil
}

// Runs a prepared Rest HTTP request to an external service, and retrieves the Goald business object from the response
func (thisReq *outgoingHttpRequest) GetBObject[ResponseType IBusinessObject](logger logging.ILogger, responseObj ResponseType) (ResponseType, hstatus.Code, Error) {
	resp, status, err := thisReq.GetResponseAs(logger, &response{Object: responseObj})
	if err != nil || resp == nil || resp.Object == nil {
		return responseObj, status, err
	}
	return resp.Object.(ResponseType), status, err
}

// Runs a prepared Rest HTTP request to an external service, and retrieves the list of Goald business objects from the response
func (thisReq *outgoingHttpRequest) GetBObjList[ResponseType IBusinessObject](logger logging.ILogger, responseList []ResponseType) ([]ResponseType, hstatus.Code, Error) {
	resp, status, err := thisReq.GetResponseAs(logger, &response{ObjectList: responseList})
	if err != nil || resp == nil || resp.ObjectList == nil {
		return responseList, status, err
	}
	return resp.ObjectList.([]ResponseType), status, err
}
