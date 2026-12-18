// ------------------------------------------------------------------------------------------------
// The code here is about how we describe endpoints
// ------------------------------------------------------------------------------------------------
package goald

import (
	"net/http"
	"strings"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/hstatus"
	"github.com/aldesgroup/goald/v2/features/reflection"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Endpoint groups
// ------------------------------------------------------------------------------------------------

type EndpointGroup struct {
	Name        string
	Description string
}

var allEndpointGroups = make(map[string]*EndpointGroup)

func NewEndpointGroup(name string, description string) *EndpointGroup {
	// a group cannot already exist with the same name
	if _, alreadyExists := allEndpointGroups[name]; alreadyExists {
		panic("an endpoint group already exists with this name: " + name)
	}

	allEndpointGroups[name] = &EndpointGroup{
		Name:        name,
		Description: description,
	}

	return allEndpointGroups[name]
}

// ------------------------------------------------------------------------------------------------
// Base structs & generic methods
// ------------------------------------------------------------------------------------------------

type iEndpoint interface {
	getMethod() string                                                           // returns the HTTP method of the endpoint (e.g., GET, POST, PUT, DELETE)
	getResourceModel() IBusinessObjectModel                                      // returns the model of the resource handled by this endpoint
	getIDProps() []IField                                                        // returns the ID properties of the resource model, typically used to identify the resource uniquely
	getOperationPath(includeIdOrRefName bool) string                             // returns the operation path, e.g., /rest/document/reduce/:id if includeIdOrRefName = true, /rest/document/reduce otherwise
	getPathAsString() string                                                     // returns the full path as a string, e.g., GET /rest/document/reduce/:id
	getLabel() string                                                            // returns the label of the endpoint
	getDescription() string                                                      // returns the description of the endpoint
	getLoadingConfig() ILoadingConfig                                            // returns the loading configuration of the endpoint
	isMultipleOutput() bool                                                      // returns true if the endpoint produces multiple output items
	hasBodyOrParamsInput() bool                                                  // returns true if the endpoint expects input in the body or as parameters
	isBodyInputRequired() bool                                                   // returns true if the body input is required for this endpoint
	isMultipleInput() bool                                                       // returns true if the endpoint accepts multiple input items
	getInputOrParamsModel() IBusinessObjectModel                                 // returns the model for the input or parameters of the endpoint
	isCalledFromWebApp() bool                                                    // returns true if the endpoint is called from a web application
	setCalledFromWebApp()                                                        // marks the endpoint as being called from a web application
	isCalledFromNativeApp() bool                                                 // returns true if the endpoint is called from a native application
	setCalledFromNativeApp()                                                     // marks the endpoint as being called from a native application
	trimBodyLoggingTo() int                                                      // returns the maximum number of characters to log for the body of the request/response
	getGroup() *EndpointGroup                                                    // returns the group to which this endpoint belongs, if any
	getOutputListLen(list any) int                                               // the number of elements in a returned object list, whatever its concrete []ResourceType is
	isPublic() bool                                                              // if true, this endpoint can be called without authentication
	isPermitted() bool                                                           // if true, the current user is allowed to call this endpoint
	isAdminOnly() bool                                                           // if true, this endpoint can only be called by admin users
	SetAdminOnly()                                                               // marks this endpoint as admin-only
	returnOne(webCtx WebContext) (any, hstatus.Code, string)                     // returns a single object as the response
	returnMany(webCtx WebContext) (any, hstatus.Code, string)                    // returns multiple objects as the response
	returnOneForOne(webCtx WebContext, input any) (any, hstatus.Code, string)    // returns a single object for a single input
	returnOneForMany(webCtx WebContext, inputs any) (any, hstatus.Code, string)  // returns a single object for multiple inputs
	returnManyForOne(webCtx WebContext, input any) (any, hstatus.Code, string)   // returns multiple objects for a single input
	returnManyForMany(webCtx WebContext, inputs any) (any, hstatus.Code, string) // returns multiple objects for multiple inputs
	resolve()                                                                    // resolves the endpoint's configuration, preparing it for use
}

// an endpoint object is parametrized by the potential objects of type I,
// and the output objects of type O, i.e. the resource type
type endpoint[ResourceType IBusinessObject] struct {
	method                 string               // get, post, put...
	resourceModelName      utils.ModelName      // the name of the objects reached through this endpoint
	resourceModel          IBusinessObjectModel // the model of the objects reached through this endpoint
	basePath               string               // the endpoint's base path, which is the lower-cased resource type name
	actionPath             string               // do we need an additional path for a non-CRUD action, like "reduce" in: "GET /document/reduce/:id"
	idProps                []IField             // the properties used to identify a specific BO instance and must be provided in the request URL
	label                  string               // short label to describe the endpoint
	description            string               // a bit longer text to describe the endpoint
	multipleOutput         bool                 // if true, then the endpoint delivers arrays of BOs, rather than a single one
	getLoadingConf         LoadingConfigGetter  // the getter for the loading configuration
	loadingConf            ILoadingConfig       // how the returned resource(s) are loaded
	bodyInputRequired      bool                 // if true, then we expect something in the request body
	multipleInput          bool                 // if true, then we expect an array of BOs in the body, rather than a single one
	inputOrParamsModelName utils.ModelName      // if bodyInputRequired = true, then this is the type of the input
	inputOrParamsModel     IBusinessObjectModel // if bodyInputRequired = true, then this is the type of the input
	calledFromWebApp       bool                 // if true then this endpoint can be called from the webapp, so the BOs involved might be synced through codegen
	calledFromNativeApp    bool                 // if true then this endpoint can be called from the native app, so the BOs involved might be synced through codegen
	logBodyFirstCharsNb    int                  // if > 0, we're logging only the n-th first chars of the body, not it's entirety
	group                  *EndpointGroup       // if not empty, this is the name of the group this endpoint belongs to, which can be used for documentation or other purposes
	public                 bool                 // if true, this endpoint can be called without authentication (e.g. a login endpoint)
	permitted              bool                 // if true, the current user is allowed to call this endpoint without explicit permissions
	adminOnly              bool                 // if true, then only admin users can access this endpoint
	// loadingConfOnce        sync.Once            // ensures the loading configuration is initialized only once
}

func (ep *endpoint[ResourceType]) getMethod() string {
	return ep.method
}

// getOutputListLen returns the number of elements held by a returned object list. Since
// isMultipleOutput() handlers actually return a concrete []ResourceType (not a []any), this
// generic method - resolved at compile time for each concrete ResourceType, no runtime
// reflection needed - is the only safe way to read that slice's length back in server code that
// only deals with iEndpoint and "any" values.
func (ep *endpoint[ResourceType]) getOutputListLen(list any) int {
	if list == nil {
		return 0
	}
	return len(list.([]ResourceType))
}

func (ep *endpoint[ResourceType]) getResourceModel() IBusinessObjectModel {
	if ep.resourceModelName != "" && ep.resourceModel == nil {
		ep.resourceModel = modelFor(ep.resourceModelName, true)
	}
	return ep.resourceModel
}

func (ep *endpoint[ResourceType]) getIDProps() []IField {
	return ep.idProps
}

func (ep *endpoint[ResourceType]) getOperationPath(includeIdOrRefName bool) string {
	operationPath := apiPath + "/" + ep.basePath
	if ep.actionPath != "" {
		if ep.actionPath[0:1] == "/" {
			operationPath += ep.actionPath
		} else {
			operationPath += "/" + ep.actionPath
		}
	}
	if includeIdOrRefName {
		for _, idProp := range ep.idProps {
			operationPath += "/:" + idProp.GetName()
		}
	}

	return operationPath
}

func (ep *endpoint[ResourceType]) getPathAsString() string {
	return ep.getMethod() + " " + ep.getOperationPath(true)
}

func (ep *endpoint[ResourceType]) getLabel() string {
	return ep.label
}

func (ep *endpoint[ResourceType]) getDescription() string {
	return ep.description
}

func (ep *endpoint[ResourceType]) getLoadingConfig() ILoadingConfig {
	core.PanicMsgIf(ep.loadingConf == nil, "The loading configuration on endpoint '%s' is nil!", ep.getPathAsString())
	return ep.loadingConf
}

func (ep *endpoint[ResourceType]) isMultipleOutput() bool {
	return ep.multipleOutput
}

func (ep *endpoint[ResourceType]) hasBodyOrParamsInput() bool {
	return ep.inputOrParamsModelName != ""
}

func (ep *endpoint[ResourceType]) isBodyInputRequired() bool {
	return ep.bodyInputRequired
}

func (ep *endpoint[ResourceType]) isMultipleInput() bool {
	return ep.multipleInput
}

func (ep *endpoint[ResourceType]) getInputOrParamsModel() IBusinessObjectModel {
	if ep.inputOrParamsModelName != "" && ep.inputOrParamsModel == nil {
		ep.inputOrParamsModel = modelFor(ep.inputOrParamsModelName, true)
	}
	return ep.inputOrParamsModel
}

func (ep *endpoint[ResourceType]) isCalledFromWebApp() bool {
	return ep.calledFromWebApp
}
func (ep *endpoint[ResourceType]) setCalledFromWebApp() {
	ep.calledFromWebApp = true
}

func (ep *endpoint[ResourceType]) isCalledFromNativeApp() bool {
	return ep.calledFromNativeApp
}

func (ep *endpoint[ResourceType]) setCalledFromNativeApp() {
	ep.calledFromNativeApp = true
}

func (ep *endpoint[ResourceType]) trimBodyLoggingTo() int {
	return ep.logBodyFirstCharsNb
}

func (ep *endpoint[ResourceType]) getGroup() *EndpointGroup {
	return ep.group
}

func (ep *endpoint[ResourceType]) isPublic() bool {
	return ep.public
}

func (ep *endpoint[ResourceType]) isPermitted() bool {
	return ep.permitted
}

func (ep *endpoint[ResourceType]) isAdminOnly() bool {
	return ep.adminOnly
}

func (ep *endpoint[ResourceType]) returnOne(webCtx WebContext) (any, hstatus.Code, string) {
	panic("no generic implementation here")
}

func (ep *endpoint[ResourceType]) returnMany(webCtx WebContext) (any, hstatus.Code, string) {
	panic("no generic implementation here")
}

func (ep *endpoint[ResourceType]) returnOneForOne(webCtx WebContext, input any) (any, hstatus.Code, string) {
	panic("no generic implementation here")
}

func (ep *endpoint[ResourceType]) returnOneForMany(webCtx WebContext, inputs any) (any, hstatus.Code, string) {
	panic("no generic implementation here")
}

func (ep *endpoint[ResourceType]) returnManyForOne(webCtx WebContext, input any) (any, hstatus.Code, string) {
	panic("no generic implementation here")
}

func (ep *endpoint[ResourceType]) returnManyForMany(webCtx WebContext, inputs any) (any, hstatus.Code, string) {
	panic("no generic implementation here")
}

func (ep *endpoint[ResourceType]) resolve() {
	ep.loadingConf = ep.getLoadingConf()

	// the loading config must be about the resource returned by the endpoint, and not about some other model
	core.PanicMsgIf(ep.loadingConf == nil, "The loading config getter returned nil for endpoint '%s'", ep.getPathAsString())
	loadedModel := ep.loadingConf.getRelationshipsOwner()
	core.PanicMsgIf(!ep.getResourceModel().isOrExtends(loadedModel.GetName()),
		"The loading config on endpoint '%s' is for model '%s', but this endpoint returns model '%s'",
		ep.getPathAsString(), loadedModel.GetName(), ep.getResourceModel().GetName())
}

// ------------------------------------------------------------------------------------------------
// Endpoint declaration & building
// ------------------------------------------------------------------------------------------------

// common part of any endpoint
func newEndpoint[InputOrParamsType, ResourceType IBusinessObject](
	multipleOutput bool,
	method string,
	getLoadingConf LoadingConfigGetter,
	bodyInputRequired bool,
	multipleInput bool,
	withURLParams bool,
) *endpoint[ResourceType] {

	resourceModelName := utils.ModelName(reflection.TypeNameOf((*new(ResourceType)), true))
	var inputOrParamsModelName utils.ModelName
	if bodyInputRequired || withURLParams {
		inputOrParamsModelName = utils.ModelName(reflection.TypeNameOf((*new(InputOrParamsType)), true))
	}

	ep := &endpoint[ResourceType]{
		method:                 method,
		resourceModelName:      resourceModelName,
		basePath:               strings.ToLower(string(resourceModelName)),
		multipleOutput:         multipleOutput,
		getLoadingConf:         getLoadingConf,
		bodyInputRequired:      bodyInputRequired,
		multipleInput:          multipleInput,
		inputOrParamsModelName: inputOrParamsModelName,
	}

	core.PanicMsgIf(getLoadingConf == nil, "The loading config getter cannot be nil for endpoint: %s", ep.getPathAsString())

	return ep
}

// Allows to add an additional path to the base path: /basepath[/additionalpath][/:targetedPropValue]
func (thisEndpoint *endpoint[ResourceType]) At(actionPath string) *endpoint[ResourceType] {
	thisEndpoint.actionPath = actionPath

	// if the action path does not end with /, add it
	if !strings.HasSuffix(thisEndpoint.actionPath, "/") {
		thisEndpoint.actionPath += "/"
	}

	return thisEndpoint
}

// Allows to add a property value to the base path: /basepath[/additionalpath][/:targetedPropValue]
func (thisEndpoint *endpoint[ResourceType]) TargetWith(idProps ...IField) *endpoint[ResourceType] {
	thisEndpoint.idProps = idProps

	return thisEndpoint
}

// Providing a short description for this endpoint
func (thisEndpoint *endpoint[ResourceType]) Label(label string) *endpoint[ResourceType] {
	thisEndpoint.label = label

	return thisEndpoint
}

// Providing a longer description for this endpoint
func (thisEndpoint *endpoint[ResourceType]) Description(description string) *endpoint[ResourceType] {
	thisEndpoint.description = description

	return thisEndpoint
}

// Indicating that this endpoint can be called from the associated web app (through Aldev),
// so that I/O code can be automatically generated within it
func (thisEndpoint *endpoint[ResourceType]) SetCalledFromWebApp() *endpoint[ResourceType] {
	thisEndpoint.calledFromWebApp = true

	// taking the opportunity to enrich the model that are impacted here
	modelFor(thisEndpoint.resourceModelName).setUsedInWebApp()
	if thisEndpoint.inputOrParamsModelName != "" {
		modelFor(thisEndpoint.inputOrParamsModelName).setUsedInWebApp()
	}

	return thisEndpoint
}

// Indicating that this endpoint can be called from the associated native app (through Aldev),
// so that I/O code can be automatically generated within it
func (thisEndpoint *endpoint[ResourceType]) SetCalledFromNativeApp() *endpoint[ResourceType] {
	thisEndpoint.calledFromNativeApp = true

	// taking the opportunity to enrich the model that are impacted here
	modelFor(thisEndpoint.resourceModelName).setUsedInNativeApp()
	if thisEndpoint.inputOrParamsModelName != "" {
		modelFor(thisEndpoint.inputOrParamsModelName).setUsedInNativeApp()
	}

	return thisEndpoint
}

// Indicating that this endpoint can be called from all apps (both web and native)
func (thisEndpoint *endpoint[ResourceType]) SetCalledFromAllApps() *endpoint[ResourceType] {
	thisEndpoint.SetCalledFromNativeApp()
	thisEndpoint.SetCalledFromWebApp()
	return thisEndpoint
}

// Avoid too many logs
func (thisEndpoint *endpoint[ResourceType]) TrimBodyLogging(trimTo int) *endpoint[ResourceType] {
	thisEndpoint.logBodyFirstCharsNb = trimTo

	return thisEndpoint
}

// Putting the endpoint in a group, which can be used for documentation or other purposes
func (thisEndpoint *endpoint[ResourceType]) InGroup(group *EndpointGroup) *endpoint[ResourceType] {
	thisEndpoint.group = group

	return thisEndpoint
}

// Marking this endpoint as callable without authentication, e.g. a login endpoint or a public health check
func (thisEndpoint *endpoint[ResourceType]) SetPublic() *endpoint[ResourceType] {
	thisEndpoint.public = true

	return thisEndpoint
}

// Marks this endpoint as permitted for the current authenticated user
// WARNING: this must be used only for a handful of endpoints, not as a way to bypass proper access control
func (thisEndpoint *endpoint[ResourceType]) SetPermitted() *endpoint[ResourceType] {
	thisEndpoint.permitted = true

	return thisEndpoint
}

// Limits this endpoint to admin users only
func (thisEndpoint *endpoint[ResourceType]) SetAdminOnly() {
	thisEndpoint.adminOnly = true
}

// ------------------------------------------------------------------------------------------------
// Public functions
// ------------------------------------------------------------------------------------------------

// Declaring an endpoint to return 1 BO instance from a GET request
func GetOne[ResourceType IBusinessObject](
	handlerFunc func(webCtx WebContext) (ResourceType, hstatus.Code, string),
	getLoadingConf LoadingConfigGetter,
) *oneForNoneEndpoint[ResourceType] {

	return handleOne(http.MethodGet, handlerFunc, getLoadingConf)
}

// Declaring an endpoint to delete 1 BO instance with a DELETE request
func DeleteOne[ResourceType IBusinessObject](
	handlerFunc func(webCtx WebContext) (ResourceType, hstatus.Code, string),
) *oneForNoneEndpoint[ResourceType] {

	return handleOne(http.MethodDelete, handlerFunc, nil)
}

// Declaring an endpoint to return 1 BO instance from 1 POSTed BO instance
func PostOneGetOne[InputType, ResourceType IBusinessObject](
	handlerFunc func(webCtx WebContext, input InputType) (ResourceType, hstatus.Code, string),
	getLoadingConf LoadingConfigGetter,
) *oneForOneEndpoint[InputType, ResourceType] {

	return handleOneForOne(http.MethodPost, handlerFunc, getLoadingConf)
}

// Declaring an endpoint to return 1 BO instance from 1 PUT BO instance
func PutOne[ResourceType IBusinessObject](
	handlerFunc func(webCtx WebContext, input ResourceType) (ResourceType, hstatus.Code, string),
	getLoadingConf LoadingConfigGetter,
) *oneForOneEndpoint[ResourceType, ResourceType] {

	return handleOneForOne(http.MethodPut, handlerFunc, getLoadingConf)
}

// Declaring an endpoint to return N BO instance from N POSTed BO instances
func PostManyGetMany[InputType, ResourceType IBusinessObject](
	handlerFunc func(webCtx WebContext, input []InputType) ([]ResourceType, hstatus.Code, string),
	getLoadingConf LoadingConfigGetter,
) *manyForManyEndpoint[InputType, ResourceType] {

	return handleManyForMany(http.MethodPost, handlerFunc, getLoadingConf)
}

// Declaring an endpoint to return N BO instance from N PUT' BO instances
func PutManyGetMany[InputType, ResourceType IBusinessObject](
	handlerFunc func(webCtx WebContext, input []InputType) ([]ResourceType, hstatus.Code, string),
	getLoadingConf LoadingConfigGetter,
) *manyForManyEndpoint[InputType, ResourceType] {

	return handleManyForMany(http.MethodPut, handlerFunc, getLoadingConf)
}

// Declaring an endpoint to return N BO instance from query parameters that are described with 1 SearchParamValues
func GetManyWithParams[ResourceType IBusinessObject, SearchParamValuesType ISearchParamValues](
	handlerFunc func(webCtx WebContext, SearchParamValues SearchParamValuesType) ([]ResourceType, hstatus.Code, string),
	getLoadingConf LoadingConfigGetter,
) *manyForOneEndpoint[SearchParamValuesType, ResourceType] {

	return handleManyForOne(http.MethodGet, handlerFunc, getLoadingConf, false)
}
