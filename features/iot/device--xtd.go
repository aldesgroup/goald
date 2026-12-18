// Generated file, do not edit!
package iot

import (
	"github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Instantiation / cache retrieval
// ------------------------------------------------------------------------------------------------

func NewDevice(id goald.BObjID) *Device {
	// TODO use sync.Pool?
	newDevice := &Device{}
	newDevice.ID = id

	return newDevice
}

func GetDeviceFrom(cache *goald.BObjCache, id goald.BObjID) *Device {
	if cachedDevice := cache.Get("Device", id); cachedDevice != nil {
		return cachedDevice.(*Device)
	}

	return nil
}

func CachedOrNewDevice(cache *goald.BObjCache, id goald.BObjID) *Device {
	if cachedDevice := GetDeviceFrom(cache, id); cachedDevice != nil {
		return cachedDevice
	}

	return cache.Set(NewDevice(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *Device) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedDevice := cache.Get("Device", bo.ID); cachedDevice != nil {
			return cachedDevice
		}
	}

	clone := &Device{}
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
	clone.Model = bo.Model
	clone.Modification = bo.Modification
	clone.ModifiedByID = bo.ModifiedByID
	clone.ModifierKind = bo.ModifierKind
	clone.Serial = bo.Serial
	clone.Status = bo.Status
	clone.StatusString = bo.StatusString

	if mode == goald.DuplicationModeONLYxFIELDS {
		return clone
	}

	if mode == goald.DuplicationModeKEEPxSAMExRELATIONSHIPS {
		clone.AssociatedUsers = bo.AssociatedUsers
		return clone
	}

	if mode != goald.DuplicationModeDUPLICATExRELATIONSHIPS {
		core.PanicMsg("Unhandle duplication mode: %s", mode)
	}

	clone.AssociatedUsers = goald.DuplicateSlice(bo.AssociatedUsers, mode, keepIDs, cache)

	return clone
}

// ------------------------------------------------------------------------------------------------
// Identification
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a Device, without using reflection
func (bo *Device) GetModelName() utils.ModelName {
	return "Device"
}

// returning whether this Device is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *Device) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *Device) GetValueAsString(propertyName string) string {
	switch propertyName {
	case "CreatedByID":
		return core.Int64ToString(int64(bo.CreatedByID))
	case "Creation":
		return core.DateToString(bo.Creation)
	case "CreatorKind":
		return core.IntToString(bo.CreatorKind.Val())
	case "ID":
		return core.Int64ToString(int64(bo.ID))
	case "Model":
		return bo.Model
	case "Modification":
		return core.DateToString(bo.Modification)
	case "ModifiedByID":
		return core.Int64ToString(int64(bo.ModifiedByID))
	case "ModifierKind":
		return core.IntToString(bo.ModifierKind.Val())
	case "Serial":
		return bo.Serial
	case "Status":
		return core.IntToString(bo.Status.Val())
	case "StatusString":
		return bo.StatusString
	default:
		return "unknown property: " + propertyName
	}
}

// setting a property's value with a given string value, without using reflection
func (bo *Device) SetValueAsString(propertyName string, valueAsString string) goald.Error {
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
	case "Model":
		bo.Model = valueAsString
	case "Modification":
		bo.Modification = core.StringToDate(valueAsString, "Modification")
	case "ModifiedByID":
		bo.ModifiedByID = goald.BObjID(core.StringToInt64(valueAsString, "ModifiedByID"))
	case "ModifierKind":
		bo.ModifierKind = goald.PrincipalKind(core.StringToInt(valueAsString, "ModifierKind"))
		core.PanicMsgIf(bo.ModifierKind.String() == "", "Could not set 'ModifierKind' to %s since it's not a listed value", valueAsString)
	case "Serial":
		bo.Serial = valueAsString
	case "Status":
		bo.Status = DeviceStatus(core.StringToInt(valueAsString, "Status"))
		core.PanicMsgIf(bo.Status.String() == "", "Could not set 'Status' to %s since it's not a listed value", valueAsString)
	case "StatusString":
		bo.StatusString = valueAsString
	}

	return goald.TechError("[SetValueAsString] Unknown property: %T.%s", bo, propertyName)
}

// ------------------------------------------------------------------------------------------------
// Explicit relationship access
// ------------------------------------------------------------------------------------------------

func (bo *Device) AddAndReturnAssociatedUsers(added goald.IUser) goald.IUser {
	bo.AssociatedUsers = append(bo.AssociatedUsers, added)
	return added
}

// ------------------------------------------------------------------------------------------------
// Generic relationship access
// ------------------------------------------------------------------------------------------------

// setting this Device's parent
func (bo *Device) SetParent(parent goald.IBusinessObject) {
	// no parent for this model
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *Device) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *Device) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {
	case "AssociatedUsers":
		targetValue, ok := value.(goald.IUser)
		if !ok {
			return goald.TechError("Expected a value of type 'goald.IUser' for 'Device.AssociatedUsers', got %T", value)
		}
		bo.AssociatedUsers = append(bo.AssociatedUsers, targetValue)
		return nil
	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *Device) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {
	case "AssociatedUsers":
		bo.AssociatedUsers = []goald.IUser{}
		return nil
	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *Device) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *Device) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {
	case "AssociatedUsers":
		associatedUsers := make([]goald.IBusinessObject, len(bo.AssociatedUsers))
		for i, target := range bo.AssociatedUsers {
			associatedUsers[i] = target
		}
		return associatedUsers, nil
	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *Device) IsModelValid() goald.Error {
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'Device.CreatorKind'", bo.CreatorKind.Val())
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'Device.ModifierKind'", bo.ModifierKind.Val())
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'Device.Status'", bo.Status.Val())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *Device) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewDevice(bo.ID)
	removed := NewDevice(bo.ID)

	otherBo := other.(*Device)

	if forLinks["AssociatedUsers"] {
		added.AssociatedUsers, removed.AssociatedUsers = goald.DiffBusinessObjectSlices(otherBo.AssociatedUsers, bo.AssociatedUsers, true)
	}

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *Device) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
	// this object is already being walked up the path: we're closing a cycle, so we cut it with a bare object
	if visits.IsVisiting(bo) {
		return visits.StubFor(bo)
	}

	// no need to walk again an object that's been fully walked already, e.g. a target shared by several objects
	if visits.IsDone(bo) {
		return bo
	}

	visits.StartVisiting(bo)

	for i, target := range bo.AssociatedUsers {
		bo.AssociatedUsers[i] = target.WithRemovedCycles(visits).(goald.IUser)
	}

	visits.EndVisiting(bo)

	return bo
}

// setting the models names on all the business objects associated with this one
func (bo *Device) SetModelNames() {
	for _, target := range bo.AssociatedUsers {
		target.SetMdl(target.GetModelName())
		target.SetModelNames()
	}
}