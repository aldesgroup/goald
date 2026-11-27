package goald

import (
	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/features/auth"
)

// ------------------------------------------------------------------------------------------------
// WebContext provides the necessary info to applicatively handle incoming HTTP requests
// ------------------------------------------------------------------------------------------------

type WebContext interface {
	restContext
	GetBloContext() BloContext
	GetResourceRefOrIDs() []string
	GetResourceLoadingConfig() ILoadingConfig
}

// default implementation for web context
type webContextImpl struct {
	*httpRequestContext // wrapping one of the server's children handling 1 request
	ep                  iEndpoint
	resourceModel       IBusinessObjectModel
	resourceRefOrIDs    []string // the IDs or refs, or whatever property values used to clearly identify a resource
	resourceLoadingConf ILoadingConfig
	bloContext          BloContext
	currentPrincipal    IPrincipal // the caller's IPrincipal, resolved from the authenticated claims via the registered findOrCreatePrincipalFunc
}

// type check
var _ WebContext = (*webContextImpl)(nil)

// constructors
func newWebContext(reqCtx *httpRequestContext, ep iEndpoint, targetRefOrIDs []string) *webContextImpl {
	return &webContextImpl{
		httpRequestContext:  reqCtx,
		ep:                  ep,
		resourceModel:       ep.getResourceModel(),
		resourceRefOrIDs:    targetRefOrIDs,
		resourceLoadingConf: ep.getLoadingConfig(),
	}
}

func (thisWebCtx *webContextImpl) GetBloContext() BloContext {
	if thisWebCtx.bloContext == nil {
		thisWebCtx.bloContext = newHttpBloContextFromWebCtx(thisWebCtx)
	}

	return thisWebCtx.bloContext
}

func (thisWebCtx *webContextImpl) getResourceModel() IBusinessObjectModel {
	if thisWebCtx.resourceModel == nil {
		thisWebCtx.resourceModel = thisWebCtx.ep.getResourceModel()
	}

	return thisWebCtx.resourceModel
}

func (thisWebCtx *webContextImpl) GetResourceRefOrIDs() []string {
	return thisWebCtx.resourceRefOrIDs
}

func (thisWebCtx *webContextImpl) GetResourceLoadingConfig() ILoadingConfig {
	return thisWebCtx.resourceLoadingConf
}

func (thisWebCtx *webContextImpl) GetCurrentPrincipal() IPrincipal {
	return thisWebCtx.currentPrincipal
}

// getPrincipalFromClaims resolves the caller's IPrincipal from its authenticated claims using the registered findOrCreatePrincipalFunc.
func (thisWebCtx *webContextImpl) getPrincipalFromClaims(claims *auth.Claims) (IPrincipal, error) {
	// TODO return cached principal if available, using

	if getFindOrCreatePrincipalFunc() == nil {
		return nil, Error("No principal resolver function registered")
	}

	principal, errFind := getFindOrCreatePrincipalFunc()(thisWebCtx.GetBloContext(), claims)
	if errFind != nil {
		return nil, ErrorC(errFind, "Failed to find or create principal from claims")
	}

	// TODO set the principal into the cache for later faster retrieval

	return principal, nil
}

// checkPrincipalAllowed verifies if the given principal is allowed to access the specified endpoint.
// The second return value indicates whether the error is technical (true) or due to access denial (false).
func (thisWebCtx *webContextImpl) checkPrincipalAllowed(principal IPrincipal, ep iEndpoint) (error, bool) {
	// checking the user has a right status
	if !core.InSlice(principalStatusesALLOWED, principal.GetPrincipalStatus()) {
		return Error("User is not active"), false
	}

	// if the endpoint allows any authenticated user
	if ep.isPermitted() {
		return nil, false
	}

	// if the endpoint is admin-only
	if ep.isAdminOnly() {
		// then only admin users are allowed
		if principal.GetPrincipalLevel().IsAdmin() {
			return nil, false
		} else {
			return Error("User does not have admin-level access for this endpoint"), false
		}
	}

	// admin users and super users are allowed to access all endpoints otherwise
	if principal.GetPrincipalLevel().IsAdmin() || principal.GetPrincipalLevel() == PrincipalLevelSUPER {
		return nil, false
	}

	// more specific access control based on the principal's kind follows here
	switch p := principal.(type) {
	case IUser:
		return thisWebCtx.checkUserAllowed(p, ep)
	default:
		return Error("Access control is not supported for principals of kind '%s'", principal.GetKind()), false
	}
}

// checkUserAllowed verifies if the given user is allowed to access the specified endpoint.
// It checks the user's status, current profile, and profile's validity, and user's access rights for the endpoint.
// The second return value indicates whether the error is technical (true) or due to access denial (false).
func (thisWebCtx *webContextImpl) checkUserAllowed(user IUser, ep iEndpoint) (error, bool) {

	// for every normie, we check the user's current profile, retrieving it first...
	currentProfile, errProf := user.GetCurrentProfile()
	if errProf != nil {
		return Error("Failed to get the user's current profile: %s", errProf), true
	}

	// ... then checking the current profile's validity
	if errCheckProf, technicalErr := currentProfile.CheckAccessAllowed(thisWebCtx.GetBloContext()); errCheckProf != nil {
		return ErrorC(errCheckProf, "Current profile is not valid for this endpoint"), technicalErr
	}

	// checking if the user has the necessary permissions for this endpoint
	// TODO

	return Error("User does not have the right permissions"), false
}
