// Generated file, do not edit!
package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Instantiation / cache retrieval
// ------------------------------------------------------------------------------------------------

func NewCurrentUser(id goald.BObjID) *CurrentUser {
	// TODO use sync.Pool?
	newCurrentUser := &CurrentUser{}
	newCurrentUser.ID = id

	return newCurrentUser
}

func GetCurrentUserFrom(cache *goald.BObjCache, id goald.BObjID) *CurrentUser {
	if cachedCurrentUser := cache.Get("CurrentUser", id); cachedCurrentUser != nil {
		return cachedCurrentUser.(*CurrentUser)
	}

	return nil
}

func CachedOrNewCurrentUser(cache *goald.BObjCache, id goald.BObjID) *CurrentUser {
	if cachedCurrentUser := GetCurrentUserFrom(cache, id); cachedCurrentUser != nil {
		return cachedCurrentUser
	}

	return cache.Set(NewCurrentUser(id))
}

// ------------------------------------------------------------------------------------------------
// Cloning
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a CurrentUser, without using reflection
func (bo *CurrentUser) Clone(withFields, withRelationships bool) goald.IBusinessObject {
	clone := &CurrentUser{}
	clone.ID = bo.ID

	if withFields {
		clone.Creation = bo.Creation
		clone.Email = bo.Email

	}

	if withRelationships {
		clone.MemberOf = bo.MemberOf
		clone.Permissions = bo.Permissions
		clone.Profiles = bo.Profiles
	}

	return clone
}

// ------------------------------------------------------------------------------------------------
// Identification
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a CurrentUser, without using reflection
func (bo *CurrentUser) GetModelName() utils.ModelName {
	return "CurrentUser"
}

// returning whether this CurrentUser is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *CurrentUser) IsNil() bool {
	return bo == nil
}
