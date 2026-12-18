// Generated file, do not edit!
package accessmgt

import (
	"github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/auth"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Instantiation / cache retrieval
// ------------------------------------------------------------------------------------------------

func NewUser(id goald.BObjID) *User {
	// TODO use sync.Pool?
	newUser := &User{}
	newUser.ID = id

	return newUser
}

func GetUserFrom(cache *goald.BObjCache, id goald.BObjID) *User {
	if cachedUser := cache.Get("User", id); cachedUser != nil {
		return cachedUser.(*User)
	}

	return nil
}

func CachedOrNewUser(cache *goald.BObjCache, id goald.BObjID) *User {
	if cachedUser := GetUserFrom(cache, id); cachedUser != nil {
		return cachedUser
	}

	return cache.Set(NewUser(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *User) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedUser := cache.Get("User", bo.ID); cachedUser != nil {
			return cachedUser
		}
	}

	clone := &User{}
	clone.ID = bo.ID
	clone.Mdl = bo.Mdl
	clone.Loaded = bo.Loaded

	if cache != nil {
		cache.Set(clone)
	}

	if !keepIDs {
		clone.ID = 0
	}

	if mode == goald.DuplicationModeBARE {
		return clone
	}

	clone.CreatedByID = bo.CreatedByID
	clone.Creation = bo.Creation
	clone.CreatorKind = bo.CreatorKind
	clone.Email = bo.Email
	clone.FirstName = bo.FirstName
	clone.FullName = bo.FullName
	clone.LastName = bo.LastName
	clone.Modification = bo.Modification
	clone.ModifiedByID = bo.ModifiedByID
	clone.ModifierKind = bo.ModifierKind
	clone.PrincipalLevel = bo.PrincipalLevel
	clone.PrincipalStatus = bo.PrincipalStatus
	clone.Realm = bo.Realm
	clone.Status = bo.Status
	clone.UniqueAuthID = bo.UniqueAuthID

	if mode == goald.DuplicationModeONLYxFIELDS {
		return clone
	}

	if mode == goald.DuplicationModeKEEPxSAMExRELATIONSHIPS {
		clone.MemberOf = bo.MemberOf
		clone.Permissions = bo.Permissions
		clone.Profiles = bo.Profiles
		return clone
	}

	if mode != goald.DuplicationModeDUPLICATExRELATIONSHIPS {
		core.PanicMsg("Unhandle duplication mode: %s", mode)
	}

	clone.MemberOf = goald.DuplicateSlice(bo.MemberOf, mode, keepIDs, cache)
	clone.Permissions = goald.DuplicateSlice(bo.Permissions, mode, keepIDs, cache)
	clone.Profiles = goald.DuplicateSlice(bo.Profiles, mode, keepIDs, cache)

	return clone
}

// ------------------------------------------------------------------------------------------------
// Identification
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a User, without using reflection
func (bo *User) GetModelName() utils.ModelName {
	return "User"
}

// returning whether this User is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *User) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *User) GetValueAsString(propertyName string) string {
	switch propertyName {
	case "CreatedByID":
		return core.Int64ToString(int64(bo.CreatedByID))
	case "Creation":
		return core.DateToString(bo.Creation)
	case "CreatorKind":
		return core.IntToString(bo.CreatorKind.Val())
	case "Email":
		return bo.Email
	case "FirstName":
		return bo.FirstName
	case "FullName":
		return bo.FullName
	case "ID":
		return core.Int64ToString(int64(bo.ID))
	case "LastName":
		return bo.LastName
	case "Modification":
		return core.DateToString(bo.Modification)
	case "ModifiedByID":
		return core.Int64ToString(int64(bo.ModifiedByID))
	case "ModifierKind":
		return core.IntToString(bo.ModifierKind.Val())
	case "PrincipalLevel":
		return core.IntToString(bo.PrincipalLevel.Val())
	case "PrincipalStatus":
		return core.IntToString(bo.PrincipalStatus.Val())
	case "Realm":
		return string(bo.Realm)
	case "Status":
		return core.IntToString(bo.Status.Val())
	case "UniqueAuthID":
		return bo.UniqueAuthID
	default:
		return "unknown property: " + propertyName
	}
}

// setting a property's value with a given string value, without using reflection
func (bo *User) SetValueAsString(propertyName string, valueAsString string) goald.Error {
	switch propertyName {
	case "CreatedByID":
		bo.CreatedByID = goald.BObjID(core.StringToInt64(valueAsString, "CreatedByID"))
	case "Creation":
		bo.Creation = core.StringToDate(valueAsString, "Creation")
	case "CreatorKind":
		bo.CreatorKind = goald.PrincipalKind(core.StringToInt(valueAsString, "CreatorKind"))
		core.PanicMsgIf(bo.CreatorKind.String() == "", "Could not set 'CreatorKind' to %s since it's not a listed value", valueAsString)
	case "Email":
		bo.Email = valueAsString
	case "FirstName":
		bo.FirstName = valueAsString
	case "FullName":
		bo.FullName = valueAsString
	case "ID":
		bo.ID = goald.BObjID(core.StringToInt64(valueAsString, "ID"))
	case "LastName":
		bo.LastName = valueAsString
	case "Modification":
		bo.Modification = core.StringToDate(valueAsString, "Modification")
	case "ModifiedByID":
		bo.ModifiedByID = goald.BObjID(core.StringToInt64(valueAsString, "ModifiedByID"))
	case "ModifierKind":
		bo.ModifierKind = goald.PrincipalKind(core.StringToInt(valueAsString, "ModifierKind"))
		core.PanicMsgIf(bo.ModifierKind.String() == "", "Could not set 'ModifierKind' to %s since it's not a listed value", valueAsString)
	case "PrincipalLevel":
		bo.PrincipalLevel = goald.PrincipalLevel(core.StringToInt(valueAsString, "PrincipalLevel"))
		core.PanicMsgIf(bo.PrincipalLevel.String() == "", "Could not set 'PrincipalLevel' to %s since it's not a listed value", valueAsString)
	case "PrincipalStatus":
		bo.PrincipalStatus = goald.PrincipalStatus(core.StringToInt(valueAsString, "PrincipalStatus"))
		core.PanicMsgIf(bo.PrincipalStatus.String() == "", "Could not set 'PrincipalStatus' to %s since it's not a listed value", valueAsString)
	case "Realm":
		bo.Realm = auth.Realm(valueAsString)
	case "Status":
		bo.Status = goald.BoStatus(core.StringToInt(valueAsString, "Status"))
		core.PanicMsgIf(bo.Status.String() == "", "Could not set 'Status' to %s since it's not a listed value", valueAsString)
	case "UniqueAuthID":
		bo.UniqueAuthID = valueAsString
	}

	return goald.TechError("[SetValueAsString] Unknown property: %T.%s", bo, propertyName)
}

// ------------------------------------------------------------------------------------------------
// Explicit relationship access
// ------------------------------------------------------------------------------------------------

func (bo *User) AddAndReturnMemberOf(added goald.IPrincipalGroup) goald.IPrincipalGroup {
	bo.MemberOf = append(bo.MemberOf, added)
	return added
}

func (bo *User) AddAndReturnPermissions(added goald.IPermission) goald.IPermission {
	bo.Permissions = append(bo.Permissions, added)
	return added
}

func (bo *User) AddAndReturnProfiles(added goald.IUserProfile) goald.IUserProfile {
	bo.Profiles = append(bo.Profiles, added)
	return added
}

// ------------------------------------------------------------------------------------------------
// Generic relationship access
// ------------------------------------------------------------------------------------------------

// setting this User's parent
func (bo *User) SetParent(parent goald.IBusinessObject) {
	// no parent for this model
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *User) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *User) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {
	case "MemberOf":
		targetValue, ok := value.(goald.IPrincipalGroup)
		if !ok {
			return goald.TechError("Expected a value of type 'goald.IPrincipalGroup' for 'User.MemberOf', got %T", value)
		}
		bo.MemberOf = append(bo.MemberOf, targetValue)
		return nil
	case "Permissions":
		targetValue, ok := value.(goald.IPermission)
		if !ok {
			return goald.TechError("Expected a value of type 'goald.IPermission' for 'User.Permissions', got %T", value)
		}
		bo.Permissions = append(bo.Permissions, targetValue)
		return nil
	case "Profiles":
		targetValue, ok := value.(goald.IUserProfile)
		if !ok {
			return goald.TechError("Expected a value of type 'goald.IUserProfile' for 'User.Profiles', got %T", value)
		}
		bo.Profiles = append(bo.Profiles, targetValue)
		return nil
	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *User) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {
	case "MemberOf":
		bo.MemberOf = []goald.IPrincipalGroup{}
		return nil
	case "Permissions":
		bo.Permissions = []goald.IPermission{}
		return nil
	case "Profiles":
		bo.Profiles = []goald.IUserProfile{}
		return nil
	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *User) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *User) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {
	case "MemberOf":
		memberOf := make([]goald.IBusinessObject, len(bo.MemberOf))
		for i, target := range bo.MemberOf {
			memberOf[i] = target
		}
		return memberOf, nil
	case "Permissions":
		permissions := make([]goald.IBusinessObject, len(bo.Permissions))
		for i, target := range bo.Permissions {
			if err := target.SetRelationshipValue("Owner", bo); err != nil { // ensuring the unique backref is set
				return nil, err
			}
			permissions[i] = target
		}
		return permissions, nil
	case "Profiles":
		profiles := make([]goald.IBusinessObject, len(bo.Profiles))
		for i, target := range bo.Profiles {
			if err := target.SetRelationshipValue("User", bo); err != nil { // ensuring the unique backref is set
				return nil, err
			}
			profiles[i] = target
		}
		return profiles, nil
	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *User) IsModelValid() goald.Error {
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'User.CreatorKind'", bo.CreatorKind.Val())
	}
	if bo.Email == "" {
		return goald.FuncError("'Email' is mandatory and must have a non-zero value")
	}
	if err := goald.CheckStringSize(bo.Email, 64, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'Email'")
	}
	if bo.FirstName == "" {
		return goald.FuncError("'FirstName' is mandatory and must have a non-zero value")
	}
	if err := goald.CheckStringSize(bo.FirstName, 24, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'FirstName'")
	}
	if bo.LastName == "" {
		return goald.FuncError("'LastName' is mandatory and must have a non-zero value")
	}
	if err := goald.CheckStringSize(bo.LastName, 32, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'LastName'")
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'User.ModifierKind'", bo.ModifierKind.Val())
	}
	if _, isLegitValue := bo.PrincipalLevel.Values()[bo.PrincipalLevel.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'User.PrincipalLevel'", bo.PrincipalLevel.Val())
	}
	if _, isLegitValue := bo.PrincipalStatus.Values()[bo.PrincipalStatus.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'User.PrincipalStatus'", bo.PrincipalStatus.Val())
	}
	if bo.Realm == "" {
		return goald.FuncError("'Realm' is mandatory and must have a non-zero value")
	}
	if err := goald.CheckStringSize(bo.Realm, 24, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'Realm'")
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'User.Status'", bo.Status.Val())
	}
	if bo.UniqueAuthID == "" {
		return goald.FuncError("'UniqueAuthID' is mandatory and must have a non-zero value")
	}
	if err := goald.CheckStringSize(bo.UniqueAuthID, 64, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'UniqueAuthID'")
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *User) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewUser(bo.ID)
	removed := NewUser(bo.ID)

	otherBo := other.(*User)

	if forLinks["MemberOf"] {
		added.MemberOf, removed.MemberOf = goald.DiffBusinessObjectSlices(otherBo.MemberOf, bo.MemberOf, true)
	}

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *User) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
	// this object is already being walked up the path: we're closing a cycle, so we cut it with a bare object
	if visits.IsVisiting(bo) {
		return visits.StubFor(bo)
	}

	// no need to walk again an object that's been fully walked already, e.g. a target shared by several objects
	if visits.IsDone(bo) {
		return bo
	}

	visits.StartVisiting(bo)

	for i, target := range bo.MemberOf {
		bo.MemberOf[i] = target.WithRemovedCycles(visits).(goald.IPrincipalGroup)
	}
	for i, target := range bo.Permissions {
		bo.Permissions[i] = target.WithRemovedCycles(visits).(goald.IPermission)
	}
	for i, target := range bo.Profiles {
		bo.Profiles[i] = target.WithRemovedCycles(visits).(goald.IUserProfile)
	}

	visits.EndVisiting(bo)

	return bo
}

// setting the models names on all the business objects associated with this one
func (bo *User) SetModelNames() {
	for _, target := range bo.MemberOf {
		target.SetMdl(target.GetModelName())
		target.SetModelNames()
	}
	for _, target := range bo.Permissions {
		target.SetMdl(target.GetModelName())
		target.SetModelNames()
	}
	for _, target := range bo.Profiles {
		target.SetMdl(target.GetModelName())
		target.SetModelNames()
	}
}