// Generated file, do not edit!
package accessmgt

import (
	"github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Instantiation / cache retrieval
// ------------------------------------------------------------------------------------------------

func NewPermission(id goald.BObjID) *Permission {
	// TODO use sync.Pool?
	newPermission := &Permission{}
	newPermission.ID = id

	return newPermission
}

func GetPermissionFrom(cache *goald.BObjCache, id goald.BObjID) *Permission {
	if cachedPermission := cache.Get("Permission", id); cachedPermission != nil {
		return cachedPermission.(*Permission)
	}

	return nil
}

func CachedOrNewPermission(cache *goald.BObjCache, id goald.BObjID) *Permission {
	if cachedPermission := GetPermissionFrom(cache, id); cachedPermission != nil {
		return cachedPermission
	}

	return cache.Set(NewPermission(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *Permission) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedPermission := cache.Get("Permission", bo.ID); cachedPermission != nil {
			return cachedPermission
		}
	}

	clone := &Permission{}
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
	clone.Modification = bo.Modification
	clone.ModifiedByID = bo.ModifiedByID
	clone.ModifierKind = bo.ModifierKind
	clone.PermissionType = bo.PermissionType
	clone.ResourceType = bo.ResourceType
	clone.Status = bo.Status

	if mode == goald.DuplicationModeONLYxFIELDS {
		return clone
	}

	if mode == goald.DuplicationModeKEEPxSAMExRELATIONSHIPS {
		clone.Owner = bo.Owner
		return clone
	}

	if mode != goald.DuplicationModeDUPLICATExRELATIONSHIPS {
		core.PanicMsg("Unhandle duplication mode: %s", mode)
	}

	if bo.Owner != nil {
		clone.Owner = bo.Owner.Duplicate(mode, keepIDs, cache).(goald.IPermissionOwner)
	}

	return clone
}

// ------------------------------------------------------------------------------------------------
// Identification
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a Permission, without using reflection
func (bo *Permission) GetModelName() utils.ModelName {
	return "Permission"
}

// returning whether this Permission is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *Permission) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *Permission) GetValueAsString(propertyName string) string {
	switch propertyName {
	case "CreatedByID":
		return core.Int64ToString(int64(bo.CreatedByID))
	case "Creation":
		return core.DateToString(bo.Creation)
	case "CreatorKind":
		return core.IntToString(bo.CreatorKind.Val())
	case "ID":
		return core.Int64ToString(int64(bo.ID))
	case "Modification":
		return core.DateToString(bo.Modification)
	case "ModifiedByID":
		return core.Int64ToString(int64(bo.ModifiedByID))
	case "ModifierKind":
		return core.IntToString(bo.ModifierKind.Val())
	case "PermissionType":
		return core.IntToString(bo.PermissionType.Val())
	case "ResourceType":
		return string(bo.ResourceType)
	case "Status":
		return core.IntToString(bo.Status.Val())
	default:
		return "unknown property: " + propertyName
	}
}

// setting a property's value with a given string value, without using reflection
func (bo *Permission) SetValueAsString(propertyName string, valueAsString string) goald.Error {
	switch propertyName {
	case "CreatedByID":
		bo.CreatedByID = goald.BObjID(core.StringToInt64(valueAsString, "CreatedByID"))
	case "Creation":
		bo.Creation = core.StringToDate(valueAsString, "Creation")
	case "CreatorKind":
		bo.CreatorKind = goald.PrincipalKind(core.StringToInt(valueAsString, "CreatorKind"))
		core.PanicMsgIf(bo.CreatorKind.String() == "", "Could not set 'CreatorKind' to %s since it's not a listed value", valueAsString)
	case "ID":
		bo.ID = goald.BObjID(core.StringToInt64(valueAsString, "ID"))
	case "Modification":
		bo.Modification = core.StringToDate(valueAsString, "Modification")
	case "ModifiedByID":
		bo.ModifiedByID = goald.BObjID(core.StringToInt64(valueAsString, "ModifiedByID"))
	case "ModifierKind":
		bo.ModifierKind = goald.PrincipalKind(core.StringToInt(valueAsString, "ModifierKind"))
		core.PanicMsgIf(bo.ModifierKind.String() == "", "Could not set 'ModifierKind' to %s since it's not a listed value", valueAsString)
	case "PermissionType":
		bo.PermissionType = goald.PermissionType(core.StringToInt(valueAsString, "PermissionType"))
		core.PanicMsgIf(bo.PermissionType.String() == "", "Could not set 'PermissionType' to %s since it's not a listed value", valueAsString)
	case "ResourceType":
		bo.ResourceType = utils.ModelName(valueAsString)
	case "Status":
		bo.Status = goald.BoStatus(core.StringToInt(valueAsString, "Status"))
		core.PanicMsgIf(bo.Status.String() == "", "Could not set 'Status' to %s since it's not a listed value", valueAsString)
	}

	return goald.TechError("[SetValueAsString] Unknown property: %T.%s", bo, propertyName)
}

// ------------------------------------------------------------------------------------------------
// Explicit relationship access
// ------------------------------------------------------------------------------------------------


// ------------------------------------------------------------------------------------------------
// Generic relationship access
// ------------------------------------------------------------------------------------------------

// setting this Permission's parent
func (bo *Permission) SetParent(parent goald.IBusinessObject) {
	bo.Owner = parent.(goald.IPermissionOwner)
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *Permission) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {
	case "Owner":
		if value == nil {
			bo.Owner = nil
		} else {
			targetValue, ok := value.(goald.IPermissionOwner)
			if !ok {
				return goald.TechError("Expected a value of type 'goald.IPermissionOwner' for 'Permission.Owner', got %T", value)
			}
			bo.Owner = targetValue
		}

		return nil
	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *Permission) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *Permission) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *Permission) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {
	case "Owner":
		return bo.Owner, nil
	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *Permission) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *Permission) IsModelValid() goald.Error {
	if bo.Owner == nil {
		return goald.FuncError("'Owner' is required on 'Permission'")
	}
	if bo.Owner.GetID() <= 0 {
		return goald.FuncError("'Owner' must reference an existing, persisted business object")
	}
	if !core.InSlice([]string{"PrincipalGroup", "User"}, string(bo.Owner.GetModelName())) {
		return goald.FuncError("Invalid target model for 'Owner'")
	}
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'Permission.CreatorKind'", bo.CreatorKind.Val())
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'Permission.ModifierKind'", bo.ModifierKind.Val())
	}
	if bo.PermissionType == 0 {
		return goald.FuncError("'PermissionType' is mandatory and must have a non-zero value")
	}
	if _, isLegitValue := bo.PermissionType.Values()[bo.PermissionType.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'Permission.PermissionType'", bo.PermissionType.Val())
	}
	if bo.ResourceType == "" {
		return goald.FuncError("'ResourceType' is mandatory and must have a non-zero value")
	}
	if err := goald.CheckStringSize(bo.ResourceType, 24, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'ResourceType'")
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'Permission.Status'", bo.Status.Val())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *Permission) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewPermission(bo.ID)
	removed := NewPermission(bo.ID)

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *Permission) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
	// this object is already being walked up the path: we're closing a cycle, so we cut it with a bare object
	if visits.IsVisiting(bo) {
		return visits.StubFor(bo)
	}

	// no need to walk again an object that's been fully walked already, e.g. a target shared by several objects
	if visits.IsDone(bo) {
		return bo
	}

	visits.StartVisiting(bo)

	if bo.Owner != nil {
		bo.Owner = bo.Owner.WithRemovedCycles(visits).(goald.IPermissionOwner)
	}

	visits.EndVisiting(bo)

	return bo
}

// setting the models names on all the business objects associated with this one
func (bo *Permission) SetModelNames() {
	if bo.Owner != nil {
		bo.Owner.SetMdl(bo.Owner.GetModelName())
		bo.Owner.SetModelNames()
	}
}