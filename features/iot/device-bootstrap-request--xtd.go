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

func NewDeviceBootstrapRequest(id goald.BObjID) *DeviceBootstrapRequest {
	// TODO use sync.Pool?
	newDeviceBootstrapRequest := &DeviceBootstrapRequest{}
	newDeviceBootstrapRequest.ID = id

	return newDeviceBootstrapRequest
}

func GetDeviceBootstrapRequestFrom(cache *goald.BObjCache, id goald.BObjID) *DeviceBootstrapRequest {
	if cachedDeviceBootstrapRequest := cache.Get("DeviceBootstrapRequest", id); cachedDeviceBootstrapRequest != nil {
		return cachedDeviceBootstrapRequest.(*DeviceBootstrapRequest)
	}

	return nil
}

func CachedOrNewDeviceBootstrapRequest(cache *goald.BObjCache, id goald.BObjID) *DeviceBootstrapRequest {
	if cachedDeviceBootstrapRequest := GetDeviceBootstrapRequestFrom(cache, id); cachedDeviceBootstrapRequest != nil {
		return cachedDeviceBootstrapRequest
	}

	return cache.Set(NewDeviceBootstrapRequest(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *DeviceBootstrapRequest) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedDeviceBootstrapRequest := cache.Get("DeviceBootstrapRequest", bo.ID); cachedDeviceBootstrapRequest != nil {
			return cachedDeviceBootstrapRequest
		}
	}

	clone := &DeviceBootstrapRequest{}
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
	clone.FactoryCertPEM = bo.FactoryCertPEM
	clone.Modification = bo.Modification
	clone.ModifiedByID = bo.ModifiedByID
	clone.ModifierKind = bo.ModifierKind
	clone.PayloadB64 = bo.PayloadB64
	clone.SignatureB64 = bo.SignatureB64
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

// getting the name of the model for a DeviceBootstrapRequest, without using reflection
func (bo *DeviceBootstrapRequest) GetModelName() utils.ModelName {
	return "DeviceBootstrapRequest"
}

// returning whether this DeviceBootstrapRequest is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *DeviceBootstrapRequest) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *DeviceBootstrapRequest) GetValueAsString(propertyName string) string {
	switch propertyName {
	case "CreatedByID":
		return core.Int64ToString(int64(bo.CreatedByID))
	case "Creation":
		return core.DateToString(bo.Creation)
	case "CreatorKind":
		return core.IntToString(bo.CreatorKind.Val())
	case "FactoryCertPEM":
		return bo.FactoryCertPEM
	case "ID":
		return core.Int64ToString(int64(bo.ID))
	case "Modification":
		return core.DateToString(bo.Modification)
	case "ModifiedByID":
		return core.Int64ToString(int64(bo.ModifiedByID))
	case "ModifierKind":
		return core.IntToString(bo.ModifierKind.Val())
	case "PayloadB64":
		return bo.PayloadB64
	case "SignatureB64":
		return bo.SignatureB64
	case "Status":
		return core.IntToString(bo.Status.Val())
	default:
		return "unknown property: " + propertyName
	}
}

// setting a property's value with a given string value, without using reflection
func (bo *DeviceBootstrapRequest) SetValueAsString(propertyName string, valueAsString string) goald.Error {
	switch propertyName {
	case "CreatedByID":
		bo.CreatedByID = goald.BObjID(core.StringToInt64(valueAsString, "CreatedByID"))
	case "Creation":
		bo.Creation = core.StringToDate(valueAsString, "Creation")
	case "CreatorKind":
		bo.CreatorKind = goald.PrincipalKind(core.StringToInt(valueAsString, "CreatorKind"))
		core.PanicMsgIf(bo.CreatorKind.String() == "", "Could not set 'CreatorKind' to %s since it's not a listed value", valueAsString)
	case "FactoryCertPEM":
		bo.FactoryCertPEM = valueAsString
	case "ID":
		bo.ID = goald.BObjID(core.StringToInt64(valueAsString, "ID"))
	case "Modification":
		bo.Modification = core.StringToDate(valueAsString, "Modification")
	case "ModifiedByID":
		bo.ModifiedByID = goald.BObjID(core.StringToInt64(valueAsString, "ModifiedByID"))
	case "ModifierKind":
		bo.ModifierKind = goald.PrincipalKind(core.StringToInt(valueAsString, "ModifierKind"))
		core.PanicMsgIf(bo.ModifierKind.String() == "", "Could not set 'ModifierKind' to %s since it's not a listed value", valueAsString)
	case "PayloadB64":
		bo.PayloadB64 = valueAsString
	case "SignatureB64":
		bo.SignatureB64 = valueAsString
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

// setting this DeviceBootstrapRequest's parent
func (bo *DeviceBootstrapRequest) SetParent(parent goald.IBusinessObject) {
	// no parent for this model
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *DeviceBootstrapRequest) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *DeviceBootstrapRequest) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *DeviceBootstrapRequest) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {

	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *DeviceBootstrapRequest) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *DeviceBootstrapRequest) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {

	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *DeviceBootstrapRequest) IsModelValid() goald.Error {
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceBootstrapRequest.CreatorKind'", bo.CreatorKind.Val())
	}
	if bo.FactoryCertPEM == "" {
		return goald.FuncError("'FactoryCertPEM' is mandatory and must have a non-zero value")
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceBootstrapRequest.ModifierKind'", bo.ModifierKind.Val())
	}
	if bo.PayloadB64 == "" {
		return goald.FuncError("'PayloadB64' is mandatory and must have a non-zero value")
	}
	if bo.SignatureB64 == "" {
		return goald.FuncError("'SignatureB64' is mandatory and must have a non-zero value")
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceBootstrapRequest.Status'", bo.Status.Val())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *DeviceBootstrapRequest) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewDeviceBootstrapRequest(bo.ID)
	removed := NewDeviceBootstrapRequest(bo.ID)

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *DeviceBootstrapRequest) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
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
func (bo *DeviceBootstrapRequest) SetModelNames() {
}