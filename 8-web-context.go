package goald

import (
	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/auth"
)

// ------------------------------------------------------------------------------------------------
// WebContext provides the necessary info to applicatively handle incoming HTTP requests
// ------------------------------------------------------------------------------------------------

type WebContext interface {
	restContext                    // a particular REST context dedicated to handling web requests
	GetResourceRefOrIDs() []string // returns the IDs or refs, or whatever property values used to clearly identify a resource being requested
	GetBloContext() BloContext     // returns the Business Logic context associated with this web context, initializing it if necessary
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
func (thisWebCtx *webContextImpl) getPrincipalFromClaims(claims *auth.Claims, configuredAdmins []string) (IPrincipal, Error) {
	// TODO return cached principal if available, using

	if getFindOrCreatePrincipalFunc() == nil {
		return nil, TechError("No principal resolver function registered")
	}

	principal, errFind := getFindOrCreatePrincipalFunc()(thisWebCtx.GetBloContext(), claims, configuredAdmins)
	if errFind != nil {
		return nil, TechErrorC(errFind, "Failed to find or create principal from claims")
	}

	// TODO set the principal into the cache for later faster retrieval

	return principal, nil
}

// checkPrincipalAllowed verifies if the given principal is allowed to access the specified endpoint.
// The second return value indicates whether the error is Error { (true) or due to access denial (false).
func (thisWebCtx *webContextImpl) checkPrincipalAllowed(principal IPrincipal, ep iEndpoint) Error {
	// checking the user has a right status
	if !core.InSlice(principalStatusesALLOWED, principal.GetPrincipalStatus()) {
		return FuncError("User is not active")
	}

	// if the endpoint allows any authenticated user
	if ep.isPermitted() {
		return nil
	}

	// if the endpoint is admin-only
	if ep.isAdminOnly() {
		// then only admin users are allowed
		if principal.GetPrincipalLevel().IsAdmin() {
			return nil
		} else {
			return FuncError("User does not have admin-level access for this endpoint")
		}
	}

	// admin users and super users are allowed to access all endpoints otherwise
	if principal.GetPrincipalLevel().IsAdmin() || principal.GetPrincipalLevel() == PrincipalLevelSUPER {
		return nil
	}

	// more specific access control based on the principal's kind follows here
	switch p := principal.(type) {
	case IUser:
		if errCheck := thisWebCtx.checkUserAllowed(p, ep); errCheck != nil {
			return errCheck
		}
	default:
		return TechError("Access control is not supported for principals of kind '%s'", principal.GetKind())
	}

	// no permission set at all? For now, this means no restriction
	if len(principal.GetAllPermissions()) == 0 {
		return nil
	}

	// TODO
	return FuncError("Access denied: no matching permissions found for this endpoint")
}

// checkUserAllowed verifies if the given user is allowed to access the specified endpoint.
// It checks the user's status, current profile, and profile's validity, and user's access rights for the endpoint.
// The second return value indicates whether the error is technical (true) or due to access denial (false).
func (thisWebCtx *webContextImpl) checkUserAllowed(user IUser, ep iEndpoint) Error {

	// for every normie, we check the user's current profile, retrieving it first...
	currentProfile, errProf := user.GetCurrentProfile()
	if errProf != nil {
		return NewErrorC(errProf, "Failed to get the user's current profile")
	}

	// ... then checking the current profile's validity
	if errCheckProf := currentProfile.CheckAccessAllowed(thisWebCtx.GetBloContext()); errCheckProf != nil {
		return NewErrorC(errCheckProf, "Current profile is not valid for this endpoint")
	}

	return nil
}
