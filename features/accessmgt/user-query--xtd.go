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

func NewUserQuery(id goald.BObjID) *UserQuery {
	// TODO use sync.Pool?
	newUserQuery := &UserQuery{}
	newUserQuery.ID = id

	return newUserQuery
}

func GetUserQueryFrom(cache *goald.BObjCache, id goald.BObjID) *UserQuery {
	if cachedUserQuery := cache.Get("UserQuery", id); cachedUserQuery != nil {
		return cachedUserQuery.(*UserQuery)
	}

	return nil
}

func CachedOrNewUserQuery(cache *goald.BObjCache, id goald.BObjID) *UserQuery {
	if cachedUserQuery := GetUserQueryFrom(cache, id); cachedUserQuery != nil {
		return cachedUserQuery
	}

	return cache.Set(NewUserQuery(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *UserQuery) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedUserQuery := cache.Get("UserQuery", bo.ID); cachedUserQuery != nil {
			return cachedUserQuery
		}
	}

	clone := &UserQuery{}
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
	clone.CreationMax = bo.CreationMax
	clone.CreationMin = bo.CreationMin
	clone.CreatorKind = bo.CreatorKind
	clone.FirstName = bo.FirstName
	clone.LastName = bo.LastName
	clone.Modification = bo.Modification
	clone.ModifiedByID = bo.ModifiedByID
	clone.ModifierKind = bo.ModifierKind
	clone.Page = bo.Page
	clone.PageSize = bo.PageSize
	clone.PrincipalLevelMin = bo.PrincipalLevelMin
	clone.PrincipalStatus = bo.PrincipalStatus
	clone.Realm = bo.Realm
	clone.Status = bo.Status
	clone.UniqueAuthID = bo.UniqueAuthID

	if mode == goald.DuplicationModeONLYxFIELDS {
		return clone
	}

	if mode == goald.DuplicationModeKEEPxSAMExRELATIONSHIPS {

		return clone
	}

	if mode != goald.DuplicationModeDUPLICATExRELATIONSHIPS {
		core.PanicMsg("Unhandle duplication mode: %s", mode)
	}



	return clone
}

// ------------------------------------------------------------------------------------------------
// Identification
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a UserQuery, without using reflection
func (bo *UserQuery) GetModelName() utils.ModelName {
	return "UserQuery"
}

// returning whether this UserQuery is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *UserQuery) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *UserQuery) GetValueAsString(propertyName string) string {
	switch propertyName {
	case "CreatedByID":
		return core.Int64ToString(int64(bo.CreatedByID))
	case "Creation":
		return core.DateToString(bo.Creation)
	case "CreationMax":
		return core.DateToString(bo.CreationMax)
	case "CreationMin":
		return core.DateToString(bo.CreationMin)
	case "CreatorKind":
		return core.IntToString(bo.CreatorKind.Val())
	case "FirstName":
		return bo.FirstName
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
	case "Page":
		return core.IntToString(bo.Page)
	case "PageSize":
		return core.IntToString(bo.PageSize)
	case "PrincipalLevelMin":
		return core.IntToString(bo.PrincipalLevelMin.Val())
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
func (bo *UserQuery) SetValueAsString(propertyName string, valueAsString string) goald.Error {
	switch propertyName {
	case "CreatedByID":
		bo.CreatedByID = goald.BObjID(core.StringToInt64(valueAsString, "CreatedByID"))
	case "Creation":
		bo.Creation = core.StringToDate(valueAsString, "Creation")
	case "CreationMax":
		bo.CreationMax = core.StringToDate(valueAsString, "CreationMax")
	case "CreationMin":
		bo.CreationMin = core.StringToDate(valueAsString, "CreationMin")
	case "CreatorKind":
		bo.CreatorKind = goald.PrincipalKind(core.StringToInt(valueAsString, "CreatorKind"))
		core.PanicMsgIf(bo.CreatorKind.String() == "", "Could not set 'CreatorKind' to %s since it's not a listed value", valueAsString)
	case "FirstName":
		bo.FirstName = valueAsString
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
	case "Page":
		bo.Page = core.StringToInt(valueAsString, "Page")
	case "PageSize":
		bo.PageSize = core.StringToInt(valueAsString, "PageSize")
	case "PrincipalLevelMin":
		bo.PrincipalLevelMin = goald.PrincipalLevel(core.StringToInt(valueAsString, "PrincipalLevelMin"))
		core.PanicMsgIf(bo.PrincipalLevelMin.String() == "", "Could not set 'PrincipalLevelMin' to %s since it's not a listed value", valueAsString)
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


// ------------------------------------------------------------------------------------------------
// Generic relationship access
// ------------------------------------------------------------------------------------------------

// setting this UserQuery's parent
func (bo *UserQuery) SetParent(parent goald.IBusinessObject) {
	// no parent for this model
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *UserQuery) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *UserQuery) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *UserQuery) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *UserQuery) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *UserQuery) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *UserQuery) IsModelValid() goald.Error {
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'UserQuery.CreatorKind'", bo.CreatorKind.Val())
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'UserQuery.ModifierKind'", bo.ModifierKind.Val())
	}
	if _, isLegitValue := bo.PrincipalLevelMin.Values()[bo.PrincipalLevelMin.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'UserQuery.PrincipalLevelMin'", bo.PrincipalLevelMin.Val())
	}
	if _, isLegitValue := bo.PrincipalStatus.Values()[bo.PrincipalStatus.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'UserQuery.PrincipalStatus'", bo.PrincipalStatus.Val())
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'UserQuery.Status'", bo.Status.Val())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *UserQuery) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewUserQuery(bo.ID)
	removed := NewUserQuery(bo.ID)

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *UserQuery) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
	// this object is already being walked up the path: we're closing a cycle, so we cut it with a bare object
	if visits.IsVisiting(bo) {
		return visits.StubFor(bo)
	}

	// no need to walk again an object that's been fully walked already, e.g. a target shared by several objects
	if visits.IsDone(bo) {
		return bo
	}

	visits.StartVisiting(bo)

	visits.EndVisiting(bo)

	return bo
}

// setting the models names on all the business objects associated with this one
func (bo *UserQuery) SetModelNames() {
}