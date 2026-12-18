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

func NewDeviceBootstrap(id goald.BObjID) *DeviceBootstrap {
	// TODO use sync.Pool?
	newDeviceBootstrap := &DeviceBootstrap{}
	newDeviceBootstrap.ID = id

	return newDeviceBootstrap
}

func GetDeviceBootstrapFrom(cache *goald.BObjCache, id goald.BObjID) *DeviceBootstrap {
	if cachedDeviceBootstrap := cache.Get("DeviceBootstrap", id); cachedDeviceBootstrap != nil {
		return cachedDeviceBootstrap.(*DeviceBootstrap)
	}

	return nil
}

func CachedOrNewDeviceBootstrap(cache *goald.BObjCache, id goald.BObjID) *DeviceBootstrap {
	if cachedDeviceBootstrap := GetDeviceBootstrapFrom(cache, id); cachedDeviceBootstrap != nil {
		return cachedDeviceBootstrap
	}

	return cache.Set(NewDeviceBootstrap(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *DeviceBootstrap) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedDeviceBootstrap := cache.Get("DeviceBootstrap", bo.ID); cachedDeviceBootstrap != nil {
			return cachedDeviceBootstrap
		}
	}

	clone := &DeviceBootstrap{}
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
	clone.DeviceID = bo.DeviceID
	clone.IotCertPEM = bo.IotCertPEM
	clone.IotChainPEM = bo.IotChainPEM
	clone.Modification = bo.Modification
	clone.ModifiedByID = bo.ModifiedByID
	clone.ModifierKind = bo.ModifierKind
	clone.ScopeID = bo.ScopeID
	clone.Status = bo.Status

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

// getting the name of the model for a DeviceBootstrap, without using reflection
func (bo *DeviceBootstrap) GetModelName() utils.ModelName {
	return "DeviceBootstrap"
}

// returning whether this DeviceBootstrap is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *DeviceBootstrap) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *DeviceBootstrap) GetValueAsString(propertyName string) string {
	switch propertyName {
	case "CreatedByID":
		return core.Int64ToString(int64(bo.CreatedByID))
	case "Creation":
		return core.DateToString(bo.Creation)
	case "CreatorKind":
		return core.IntToString(bo.CreatorKind.Val())
	case "DeviceID":
		return bo.DeviceID
	case "ID":
		return core.Int64ToString(int64(bo.ID))
	case "IotCertPEM":
		return bo.IotCertPEM
	case "IotChainPEM":
		return bo.IotChainPEM
	case "Modification":
		return core.DateToString(bo.Modification)
	case "ModifiedByID":
		return core.Int64ToString(int64(bo.ModifiedByID))
	case "ModifierKind":
		return core.IntToString(bo.ModifierKind.Val())
	case "ScopeID":
		return bo.ScopeID
	case "Status":
		return core.IntToString(bo.Status.Val())
	default:
		return "unknown property: " + propertyName
	}
}

// setting a property's value with a given string value, without using reflection
func (bo *DeviceBootstrap) SetValueAsString(propertyName string, valueAsString string) goald.Error {
	switch propertyName {
	case "CreatedByID":
		bo.CreatedByID = goald.BObjID(core.StringToInt64(valueAsString, "CreatedByID"))
	case "Creation":
		bo.Creation = core.StringToDate(valueAsString, "Creation")
	case "CreatorKind":
		bo.CreatorKind = goald.PrincipalKind(core.StringToInt(valueAsString, "CreatorKind"))
		core.PanicMsgIf(bo.CreatorKind.String() == "", "Could not set 'CreatorKind' to %s since it's not a listed value", valueAsString)
	case "DeviceID":
		bo.DeviceID = valueAsString
	case "ID":
		bo.ID = goald.BObjID(core.StringToInt64(valueAsString, "ID"))
	case "IotCertPEM":
		bo.IotCertPEM = valueAsString
	case "IotChainPEM":
		bo.IotChainPEM = valueAsString
	case "Modification":
		bo.Modification = core.StringToDate(valueAsString, "Modification")
	case "ModifiedByID":
		bo.ModifiedByID = goald.BObjID(core.StringToInt64(valueAsString, "ModifiedByID"))
	case "ModifierKind":
		bo.ModifierKind = goald.PrincipalKind(core.StringToInt(valueAsString, "ModifierKind"))
		core.PanicMsgIf(bo.ModifierKind.String() == "", "Could not set 'ModifierKind' to %s since it's not a listed value", valueAsString)
	case "ScopeID":
		bo.ScopeID = valueAsString
	case "Status":
		bo.Status = BootstrapStatus(core.StringToInt(valueAsString, "Status"))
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

// setting this DeviceBootstrap's parent
func (bo *DeviceBootstrap) SetParent(parent goald.IBusinessObject) {
	// no parent for this model
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *DeviceBootstrap) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *DeviceBootstrap) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *DeviceBootstrap) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *DeviceBootstrap) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *DeviceBootstrap) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *DeviceBootstrap) IsModelValid() goald.Error {
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceBootstrap.CreatorKind'", bo.CreatorKind.Val())
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceBootstrap.ModifierKind'", bo.ModifierKind.Val())
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceBootstrap.Status'", bo.Status.Val())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *DeviceBootstrap) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewDeviceBootstrap(bo.ID)
	removed := NewDeviceBootstrap(bo.ID)

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *DeviceBootstrap) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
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
func (bo *DeviceBootstrap) SetModelNames() {
}