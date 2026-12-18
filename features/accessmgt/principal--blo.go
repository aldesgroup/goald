package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/auth"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ----------------------------------------------------------------------------
// Principal business object implementing the goald.IPrincipal interface
// ----------------------------------------------------------------------------

// type check
var _ goald.IPrincipal = (*Principal)(nil)

func (thisPrincipal *Principal) GetKind() goald.PrincipalKind {
	panic("To implement in a concrete type")
}

func (thisPrincipal *Principal) GetPrincipalStatus() goald.PrincipalStatus {
	return thisPrincipal.PrincipalStatus
}

func (thisPrincipal *Principal) GetPrincipalLevel() goald.PrincipalLevel {
	return thisPrincipal.PrincipalLevel
}

func (thisPrincipal *Principal) GetRealm() auth.Realm {
	return thisPrincipal.Realm
}

func (thisPrincipal *Principal) GetUniqueAuthID() string {
	return thisPrincipal.UniqueAuthID
}

func (thisPrincipal *Principal) GetLabel() string {
	panic("To implement in a concrete type")
}

func (thisPrincipal *Principal) GetMemberships() []goald.IPrincipalGroup {
	return thisPrincipal.MemberOf
}

func (thisPrincipal *Principal) GetAllPermissions() map[utils.ModelName]goald.IPermission {
	if thisPrincipal.allPermissions == nil {
		thisPrincipal.allPermissions = make(map[utils.ModelName]goald.IPermission)

		// populate allPermissions with the principal's direct permissions
		for _, permission := range thisPrincipal.Permissions {
			thisPrincipal.allPermissions[permission.GetResourceType()] = permission
		}

		// populate allPermissions with the permissions inherited from the principal's groups
		for _, group := range thisPrincipal.MemberOf {
			for _, groupPermission := range group.GetPermissions() {
				individualPermission := thisPrincipal.allPermissions[groupPermission.GetResourceType()]
				if individualPermission == nil || groupPermission.GetType().Val() > individualPermission.GetType().Val() {
					thisPrincipal.allPermissions[groupPermission.GetResourceType()] = groupPermission
				}
			}
		}
	}

	return thisPrincipal.allPermissions
}

// ----------------------------------------------------------------------------
// Overriding hooks
// ----------------------------------------------------------------------------

func (thisPrincipal *Principal) CheckAndChangeBeforeUpdate(bloCtx goald.BloContext, instore goald.IBusinessObject) goald.Error {
	// retrieving the instore principal
	instoreUser := instore.(goald.IPrincipal)

	// some checks, on stuff that really shouldn't change for the principal
	if thisPrincipal.GetRealm() != instoreUser.GetRealm() {
		return goald.FuncError("Realm cannot be changed for the user (for now)")
	}
	if thisPrincipal.GetUniqueAuthID() != instoreUser.GetUniqueAuthID() {
		return goald.FuncError("UniqueAuthID cannot be changed for the user (for now)")
	}

	// these things can't change, unless the current user is an admin (for now)
	if !bloCtx.GetCurrentPrincipal().GetPrincipalLevel().IsAdmin() {
		if thisPrincipal.GetPrincipalStatus() != instoreUser.GetPrincipalStatus() {
			return goald.FuncError("Principal status cannot be changed for the user (for now)")
		}
		if thisPrincipal.GetPrincipalLevel() != instoreUser.GetPrincipalLevel() {
			return goald.FuncError("Principal level cannot be changed for the user (for now)")
		}
	}

	return nil
}
