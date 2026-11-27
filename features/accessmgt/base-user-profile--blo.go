package accessmgt

import (
	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald"
	g "github.com/aldesgroup/goald"
)

// ----------------------------------------------------------------------------
// Implementing IUserProfile
// ----------------------------------------------------------------------------

// type check
var _ goald.IUserProfile = (*BaseUserProfile)(nil)

// GetUser implements [IUserProfile].
func (thisProfile *BaseUserProfile) GetUser() goald.IUser {
	return thisProfile.User
}

// GetProfileStatus implements [IUserProfile].
func (thisProfile *BaseUserProfile) GetProfileStatus() goald.PrincipalStatus {
	return thisProfile.ProfileStatus
}

// SetProfileStatus implements [IUserProfile].
func (thisProfile *BaseUserProfile) SetProfileStatus(status goald.PrincipalStatus) {
	thisProfile.ProfileStatus = status
}

// GetCurrentProfileLoading implements [IUserProfile].
func (thisProfile *BaseUserProfile) GetCurrentProfileLoading() goald.ILoadingConfig {
	panic("unimplemented: this should be done for a concrete (i.e. non abstract) implementation of IUserProfile")
}

var profileStatusesALLOWED = []goald.PrincipalStatus{
	goald.PrincipalStatusACTIVE,
	goald.PrincipalStatusTOxCONFIRM,
}

// CheckAccessAllowed implements [goald.IUserProfile].
func (thisProfile *BaseUserProfile) CheckAccessAllowed(bloCtx goald.BloContext) (error, bool) {
	// checking the current profile's status
	if !core.InSlice(profileStatusesALLOWED, thisProfile.GetProfileStatus()) {
		return goald.Error("User's current profile is not active"), false
	}

	return nil, false
}

// ----------------------------------------------------------------------------
// Overriding generic lifecycle hooks
// ----------------------------------------------------------------------------

func (thisProfile *BaseUserProfile) ChangeBeforeInsert(bloCtx g.BloContext) error {
	// TODO see later the business rules for this
	// for now, the default behaviour is to make the profile active
	thisProfile.SetProfileStatus(goald.PrincipalStatusACTIVE)

	return nil
}

func (thisProfile BaseUserProfile) CheckAndChangeBeforeUpdate(bloCtx goald.BloContext, instore goald.IBusinessObject) error {
	// casting
	profileInDB := instore.(goald.IUserProfile)

	// the user should not change during an update
	if thisProfile.GetUser() == nil || thisProfile.GetUser().GetID() != profileInDB.GetUser().GetID() {
		return goald.Error("User cannot be changed for an existing profile")
	}

	// the profile status should not change during an update, unless the current user is an admin (for now)
	if !bloCtx.GetCurrentPrincipal().GetPrincipalLevel().IsAdmin() && thisProfile.GetProfileStatus() != profileInDB.GetProfileStatus() {
		return goald.Error("Profile status cannot be changed by a non-admin user")
	}

	return nil
}
