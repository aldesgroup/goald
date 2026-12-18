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

func NewPrincipalGroup(id goald.BObjID) *PrincipalGroup {
	// TODO use sync.Pool?
	newPrincipalGroup := &PrincipalGroup{}
	newPrincipalGroup.ID = id

	return newPrincipalGroup
}

func GetPrincipalGroupFrom(cache *goald.BObjCache, id goald.BObjID) *PrincipalGroup {
	if cachedPrincipalGroup := cache.Get("PrincipalGroup", id); cachedPrincipalGroup != nil {
		return cachedPrincipalGroup.(*PrincipalGroup)
	}

	return nil
}

func CachedOrNewPrincipalGroup(cache *goald.BObjCache, id goald.BObjID) *PrincipalGroup {
	if cachedPrincipalGroup := GetPrincipalGroupFrom(cache, id); cachedPrincipalGroup != nil {
		return cachedPrincipalGroup
	}

	return cache.Set(NewPrincipalGroup(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *PrincipalGroup) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedPrincipalGroup := cache.Get("PrincipalGroup", bo.ID); cachedPrincipalGroup != nil {
			return cachedPrincipalGroup
		}
	}

	clone := &PrincipalGroup{}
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
	clone.Description = bo.Description
	clone.Modification = bo.Modification
	clone.ModifiedByID = bo.ModifiedByID
	clone.ModifierKind = bo.ModifierKind
	clone.Name = bo.Name
	clone.Status = bo.Status

	if mode == goald.DuplicationModeONLYxFIELDS {
		return clone
	}

	if mode == goald.DuplicationModeKEEPxSAMExRELATIONSHIPS {
		clone.Members = bo.Members
		clone.Permissions = bo.Permissions
		return clone
	}

	if mode != goald.DuplicationModeDUPLICATExRELATIONSHIPS {
		core.PanicMsg("Unhandle duplication mode: %s", mode)
	}

	clone.Members = goald.DuplicateSlice(bo.Members, mode, keepIDs, cache)
	clone.Permissions = goald.DuplicateSlice(bo.Permissions, mode, keepIDs, cache)

	return clone
}

// ------------------------------------------------------------------------------------------------
// Identification
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a PrincipalGroup, without using reflection
func (bo *PrincipalGroup) GetModelName() utils.ModelName {
	return "PrincipalGroup"
}

// returning whether this PrincipalGroup is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *PrincipalGroup) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *PrincipalGroup) GetValueAsString(propertyName string) string {
	switch propertyName {
	case "CreatedByID":
		return core.Int64ToString(int64(bo.CreatedByID))
	case "Creation":
		return core.DateToString(bo.Creation)
	case "CreatorKind":
		return core.IntToString(bo.CreatorKind.Val())
	case "Description":
		return bo.Description
	case "ID":
		return core.Int64ToString(int64(bo.ID))
	case "Modification":
		return core.DateToString(bo.Modification)
	case "ModifiedByID":
		return core.Int64ToString(int64(bo.ModifiedByID))
	case "ModifierKind":
		return core.IntToString(bo.ModifierKind.Val())
	case "Name":
		return bo.Name
	case "Status":
		return core.IntToString(bo.Status.Val())
	default:
		return "unknown property: " + propertyName
	}
}

// setting a property's value with a given string value, without using reflection
func (bo *PrincipalGroup) SetValueAsString(propertyName string, valueAsString string) goald.Error {
	switch propertyName {
	case "CreatedByID":
		bo.CreatedByID = goald.BObjID(core.StringToInt64(valueAsString, "CreatedByID"))
	case "Creation":
		bo.Creation = core.StringToDate(valueAsString, "Creation")
	case "CreatorKind":
		bo.CreatorKind = goald.PrincipalKind(core.StringToInt(valueAsString, "CreatorKind"))
		core.PanicMsgIf(bo.CreatorKind.String() == "", "Could not set 'CreatorKind' to %s since it's not a listed value", valueAsString)
	case "Description":
		bo.Description = valueAsString
	case "ID":
		bo.ID = goald.BObjID(core.StringToInt64(valueAsString, "ID"))
	case "Modification":
		bo.Modification = core.StringToDate(valueAsString, "Modification")
	case "ModifiedByID":
		bo.ModifiedByID = goald.BObjID(core.StringToInt64(valueAsString, "ModifiedByID"))
	case "ModifierKind":
		bo.ModifierKind = goald.PrincipalKind(core.StringToInt(valueAsString, "ModifierKind"))
		core.PanicMsgIf(bo.ModifierKind.String() == "", "Could not set 'ModifierKind' to %s since it's not a listed value", valueAsString)
	case "Name":
		bo.Name = valueAsString
	case "Status":
		bo.Status = goald.BoStatus(core.StringToInt(valueAsString, "Status"))
		core.PanicMsgIf(bo.Status.String() == "", "Could not set 'Status' to %s since it's not a listed value", valueAsString)
	}

	return goald.TechError("[SetValueAsString] Unknown property: %T.%s", bo, propertyName)
}

// ------------------------------------------------------------------------------------------------
// Explicit relationship access
// ------------------------------------------------------------------------------------------------

func (bo *PrincipalGroup) AddAndReturnMembers(added goald.IPrincipal) goald.IPrincipal {
	bo.Members = append(bo.Members, added)
	return added
}

func (bo *PrincipalGroup) AddAndReturnPermissions(added goald.IPermission) goald.IPermission {
	bo.Permissions = append(bo.Permissions, added)
	return added
}

// ------------------------------------------------------------------------------------------------
// Generic relationship access
// ------------------------------------------------------------------------------------------------

// setting this PrincipalGroup's parent
func (bo *PrincipalGroup) SetParent(parent goald.IBusinessObject) {
	// no parent for this model
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *PrincipalGroup) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *PrincipalGroup) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {
	case "Members":
		targetValue, ok := value.(goald.IPrincipal)
		if !ok {
			return goald.TechError("Expected a value of type 'goald.IPrincipal' for 'PrincipalGroup.Members', got %T", value)
		}
		bo.Members = append(bo.Members, targetValue)
		return nil
	case "Permissions":
		targetValue, ok := value.(goald.IPermission)
		if !ok {
			return goald.TechError("Expected a value of type 'goald.IPermission' for 'PrincipalGroup.Permissions', got %T", value)
		}
		bo.Permissions = append(bo.Permissions, targetValue)
		return nil
	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *PrincipalGroup) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {
	case "Members":
		bo.Members = []goald.IPrincipal{}
		return nil
	case "Permissions":
		bo.Permissions = []goald.IPermission{}
		return nil
	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *PrincipalGroup) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *PrincipalGroup) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {
	case "Members":
		members := make([]goald.IBusinessObject, len(bo.Members))
		for i, target := range bo.Members {
			members[i] = target
		}
		return members, nil
	case "Permissions":
		permissions := make([]goald.IBusinessObject, len(bo.Permissions))
		for i, target := range bo.Permissions {
			if err := target.SetRelationshipValue("Owner", bo); err != nil { // ensuring the unique backref is set
				return nil, err
			}
			permissions[i] = target
		}
		return permissions, nil
	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *PrincipalGroup) IsModelValid() goald.Error {
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'PrincipalGroup.CreatorKind'", bo.CreatorKind.Val())
	}
	if err := goald.CheckStringSize(bo.Description, 64, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'Description'")
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'PrincipalGroup.ModifierKind'", bo.ModifierKind.Val())
	}
	if bo.Name == "" {
		return goald.FuncError("'Name' is mandatory and must have a non-zero value")
	}
	if err := goald.CheckStringSize(bo.Name, 24, 0); err != nil {
		return goald.NewErrorC(err, "Invalid value for 'Name'")
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'PrincipalGroup.Status'", bo.Status.Val())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *PrincipalGroup) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewPrincipalGroup(bo.ID)
	removed := NewPrincipalGroup(bo.ID)

	otherBo := other.(*PrincipalGroup)

	if forLinks["Members"] {
		added.Members, removed.Members = goald.DiffBusinessObjectSlices(otherBo.Members, bo.Members, true)
	}

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *PrincipalGroup) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
	// this object is already being walked up the path: we're closing a cycle, so we cut it with a bare object
	if visits.IsVisiting(bo) {
		return visits.StubFor(bo)
	}

	// no need to walk again an object that's been fully walked already, e.g. a target shared by several objects
	if visits.IsDone(bo) {
		return bo
	}

	visits.StartVisiting(bo)

	for i, target := range bo.Members {
		bo.Members[i] = target.WithRemovedCycles(visits).(goald.IPrincipal)
	}
	for i, target := range bo.Permissions {
		bo.Permissions[i] = target.WithRemovedCycles(visits).(goald.IPermission)
	}

	visits.EndVisiting(bo)

	return bo
}

// setting the models names on all the business objects associated with this one
func (bo *PrincipalGroup) SetModelNames() {
	for _, target := range bo.Members {
		target.SetMdl(target.GetModelName())
		target.SetModelNames()
	}
	for _, target := range bo.Permissions {
		target.SetMdl(target.GetModelName())
		target.SetModelNames()
	}
}