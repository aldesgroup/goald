package goald

import (
	"sync"

	"github.com/aldesgroup/goald/v2/features/auth"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// Allowing a user or user group to operate on a URI Path
type IPermission interface {
	IBusinessObject
	GetOwner() IPermissionOwner       // returns the owner of the authorization
	GetResourceType() utils.ModelName // returns the resource this permission applies to
	GetType() PermissionType          // returns the type of the permission (read, write, delete)
}

// IPermissionOwner represents an entity that can own permissions
type IPermissionOwner interface {
	IBusinessObject
	GetPermissions() []IPermission // returns the list of permissions associated with this entity
}

// IPrincipal represents an authenticated entity that can act on the system and hold permissions,
// whether it is a physical user or an external caller app; it is what "who is calling?" should resolve to
type IPrincipal interface {
	IPermissionOwner
	GetKind() PrincipalKind                             // returns the kind of this principal
	GetPrincipalStatus() PrincipalStatus                // returns the status of the principal
	GetPrincipalLevel() PrincipalLevel                  // returns the level of the principal
	GetRealm() auth.Realm                               // returns the realm to which this principal belongs
	GetUniqueAuthID() string                            // returns the unique identifier used for authentication
	GetLabel() string                                   // returns the label of this principal (full name for a user, service name for an app)
	GetMemberships() []IPrincipalGroup                  // returns the list of user groups the user is a member of
	GetAllPermissions() map[utils.ModelName]IPermission // returns all permissions associated with this principal, including those inherited from groups
}

// IUser represents a physical user in the system
type IUser interface {
	IPrincipal
	GetProfiles() []IUserProfile              // returns the list of profiles associated with this user
	GetCurrentProfile() (IUserProfile, Error) // returns the profile currently in use by the user
}

// IUserProfile represents a profile associated with a user in a given application
type IUserProfile interface {
	IBusinessObject
	GetUser() IUser                           // returns the user associated with this profile
	GetProfileStatus() PrincipalStatus        // returns the status of the user associated with this profile
	GetCurrentProfileLoading() ILoadingConfig // returns the loading configuration to use when loading the profile with the current user

	// checks if access is allowed for this profile and returns an error if not;
	CheckAccessAllowed(BloContext) Error
}

// IPrincipalGroup represents a group of principals in the system
type IPrincipalGroup interface {
	IPermissionOwner
	GetName() string          // returns the name of the principal group
	GetDescription() string   // returns the description of the principal group
	GetMembers() []IPrincipal // returns the list of principals that are members of this principal group
}

// ------------------------------------------------------------------------------------------------
// findOrCreatePrincipalFunc is responsible for mapping the claims obtained from a validated bearer token
// ------------------------------------------------------------------------------------------------

// findOrCreatePrincipalFunc defines the signature for a function that maps the claims obtained from a validated bearer token to an IPrincipal.
// An implementation should tell the kinds of principals apart based on the claims; it may create new users,
// but should only look up other kinds of principals (e.g. external caller apps), never create them.
type findOrCreatePrincipalFunc func(bloCtx BloContext, claims *auth.Claims, configuredAdmins []string) (IPrincipal, Error)

var findOrCreatePrincipalFn findOrCreatePrincipalFunc
var findOrCreatePrincipalFnMx sync.Mutex

// RegisterFindOrCreatePrincipalFunc registers the application-specific function used to resolve or create an IPrincipal from the claims obtained
// from a validated bearer token. It also associates the given principal kind with the corresponding business object model.
func RegisterFindOrCreatePrincipalFunc(kind PrincipalKind, mdlName utils.ModelName, fn findOrCreatePrincipalFunc) {
	// since we're touching a map here...
	findOrCreatePrincipalFnMx.Lock()
	defer findOrCreatePrincipalFnMx.Unlock()

	principalKindToModel[kind] = mdlName
	if findOrCreatePrincipalFn != nil {
		panic("Principal resolver function is already registered")
	}

	findOrCreatePrincipalFn = fn
}

// getFindOrCreatePrincipalFunc returns the currently registered findOrCreatePrincipalFunc, or nil if none is registered.
func getFindOrCreatePrincipalFunc() findOrCreatePrincipalFunc {
	return findOrCreatePrincipalFn
}
