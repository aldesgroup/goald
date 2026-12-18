// Generated file, do not edit!
package iot

import (
	"github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/i18n"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Instantiation / cache retrieval
// ------------------------------------------------------------------------------------------------

func NewDeviceLinkRequest(id goald.BObjID) *DeviceLinkRequest {
	// TODO use sync.Pool?
	newDeviceLinkRequest := &DeviceLinkRequest{}
	newDeviceLinkRequest.ID = id

	return newDeviceLinkRequest
}

func GetDeviceLinkRequestFrom(cache *goald.BObjCache, id goald.BObjID) *DeviceLinkRequest {
	if cachedDeviceLinkRequest := cache.Get("DeviceLinkRequest", id); cachedDeviceLinkRequest != nil {
		return cachedDeviceLinkRequest.(*DeviceLinkRequest)
	}

	return nil
}

func CachedOrNewDeviceLinkRequest(cache *goald.BObjCache, id goald.BObjID) *DeviceLinkRequest {
	if cachedDeviceLinkRequest := GetDeviceLinkRequestFrom(cache, id); cachedDeviceLinkRequest != nil {
		return cachedDeviceLinkRequest
	}

	return cache.Set(NewDeviceLinkRequest(id))
}

// ------------------------------------------------------------------------------------------------
// Duplication
// ------------------------------------------------------------------------------------------------

func (bo *DeviceLinkRequest) Duplicate(mode goald.DuplicationMode, keepIDs bool, optCache ...*goald.BObjCache) goald.IBusinessObject {
	cache := goald.GetDuplicationCache(mode, optCache...)
	if cache != nil {
		if cachedDeviceLinkRequest := cache.Get("DeviceLinkRequest", bo.ID); cachedDeviceLinkRequest != nil {
			return cachedDeviceLinkRequest
		}
	}

	clone := &DeviceLinkRequest{}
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
	clone.UserFullName = bo.UserFullName
	clone.UserID = bo.UserID
	clone.VerificationCode = bo.VerificationCode

	if mode == goald.DuplicationModeONLYxFIELDS {
		return clone
	}

	if mode == goald.DuplicationModeKEEPxSAMExRELATIONSHIPS {
		clone.ENTranslation = bo.ENTranslation
		clone.ForWho = bo.ForWho
		clone.MainContact = bo.MainContact
		clone.Users = bo.Users
		return clone
	}

	if mode != goald.DuplicationModeDUPLICATExRELATIONSHIPS {
		core.PanicMsg("Unhandle duplication mode: %s", mode)
	}

	if bo.ENTranslation != nil {
		clone.ENTranslation = bo.ENTranslation.Duplicate(mode, keepIDs, cache).(*i18n.Translation)
	}
	if bo.ForWho != nil {
		clone.ForWho = bo.ForWho.Duplicate(mode, keepIDs, cache).(goald.IUser)
	}
	if bo.MainContact != nil {
		clone.MainContact = bo.MainContact.Duplicate(mode, keepIDs, cache).(goald.IUser)
	}
	clone.Users = goald.DuplicateSlice(bo.Users, mode, keepIDs, cache)

	return clone
}

// ------------------------------------------------------------------------------------------------
// Identification
// ------------------------------------------------------------------------------------------------

// getting the name of the model for a DeviceLinkRequest, without using reflection
func (bo *DeviceLinkRequest) GetModelName() utils.ModelName {
	return "DeviceLinkRequest"
}

// returning whether this DeviceLinkRequest is nil; works even on a nil pointer, which a nil check on the interface wouldn't detect
func (bo *DeviceLinkRequest) IsNil() bool {
	return bo == nil
}

// ------------------------------------------------------------------------------------------------
// Property values <-> string conversion
// ------------------------------------------------------------------------------------------------

// getting a property's value as a string, without using reflection
func (bo *DeviceLinkRequest) GetValueAsString(propertyName string) string {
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
	case "UserFullName":
		return bo.UserFullName
	case "UserID":
		return core.IntToString(bo.UserID)
	case "VerificationCode":
		return bo.VerificationCode
	default:
		return "unknown property: " + propertyName
	}
}

// setting a property's value with a given string value, without using reflection
func (bo *DeviceLinkRequest) SetValueAsString(propertyName string, valueAsString string) goald.Error {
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
		bo.Status = goald.BoStatus(core.StringToInt(valueAsString, "Status"))
		core.PanicMsgIf(bo.Status.String() == "", "Could not set 'Status' to %s since it's not a listed value", valueAsString)
	case "UserFullName":
		bo.UserFullName = valueAsString
	case "UserID":
		bo.UserID = core.StringToInt(valueAsString, "UserID")
	case "VerificationCode":
		bo.VerificationCode = valueAsString
	}

	return goald.TechError("[SetValueAsString] Unknown property: %T.%s", bo, propertyName)
}

// ------------------------------------------------------------------------------------------------
// Explicit relationship access
// ------------------------------------------------------------------------------------------------

func (bo *DeviceLinkRequest) AddAndReturnUsers(added goald.IUser) goald.IUser {
	bo.Users = append(bo.Users, added)
	return added
}

// ------------------------------------------------------------------------------------------------
// Generic relationship access
// ------------------------------------------------------------------------------------------------

// setting this DeviceLinkRequest's parent
func (bo *DeviceLinkRequest) SetParent(parent goald.IBusinessObject) {
	// no parent for this model
}

// setting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *DeviceLinkRequest) SetRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {
	case "ENTranslation":
		if value == nil {
			bo.ENTranslation = nil
		} else {
			targetValue, ok := value.(*i18n.Translation)
			if !ok {
				return goald.TechError("Expected a value of type '*i18n.Translation' for 'DeviceLinkRequest.ENTranslation', got %T", value)
			}
			bo.ENTranslation = targetValue
		}

		return nil
	case "ForWho":
		if value == nil {
			bo.ForWho = nil
		} else {
			targetValue, ok := value.(goald.IUser)
			if !ok {
				return goald.TechError("Expected a value of type 'goald.IUser' for 'DeviceLinkRequest.ForWho', got %T", value)
			}
			bo.ForWho = targetValue
		}

		return nil
	case "MainContact":
		if value == nil {
			bo.MainContact = nil
		} else {
			targetValue, ok := value.(goald.IUser)
			if !ok {
				return goald.TechError("Expected a value of type 'goald.IUser' for 'DeviceLinkRequest.MainContact', got %T", value)
			}
			bo.MainContact = targetValue
		}

		return nil
	}

	return goald.TechError("[SetRelationshipValue] Unknown or non-single-valued relationship: %T.%s", bo, relationshipName)
}

// appending a target to a multi-valued relationship, given the relationship's name, without using reflection
func (bo *DeviceLinkRequest) AddRelationshipValue(relationshipName string, value goald.IBusinessObject) goald.Error {
	switch relationshipName {
	case "Users":
		targetValue, ok := value.(goald.IUser)
		if !ok {
			return goald.TechError("Expected a value of type 'goald.IUser' for 'DeviceLinkRequest.Users', got %T", value)
		}
		bo.Users = append(bo.Users, targetValue)
		return nil
	}

	return goald.TechError("[AddRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// resetting a multi-valued relationship to an empty slice, given the relationship's name, without using reflection
func (bo *DeviceLinkRequest) ClearRelationshipValue(relationshipName string) goald.Error {
	switch relationshipName {
	case "Users":
		bo.Users = []goald.IUser{}
		return nil
	}

	return goald.TechError("[ClearRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a single-valued relationship's target, given the relationship's name, without using reflection
func (bo *DeviceLinkRequest) GetSingleRelationshipValue(relationshipName string) (goald.IBusinessObject, goald.Error) {
	switch relationshipName {
	case "ENTranslation":
		return bo.ENTranslation, nil
	case "ForWho":
		return bo.ForWho, nil
	case "MainContact":
		return bo.MainContact, nil
	}

	return nil, goald.TechError("[GetSingleRelationshipValue]Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// getting a multi-valued relationship's targets, given the relationship's name, without using reflection
func (bo *DeviceLinkRequest) GetMultipleRelationshipValue(relationshipName string) ([]goald.IBusinessObject, goald.Error) {
	switch relationshipName {
	case "Users":
		users := make([]goald.IBusinessObject, len(bo.Users))
		for i, target := range bo.Users {
			users[i] = target
		}
		return users, nil
	}

	return nil, goald.TechError("[GetMultipleRelationshipValue] Unknown or non-multi-valued relationship: %T.%s", bo, relationshipName)
}

// ------------------------------------------------------------------------------------------------
// Model validity check
// ------------------------------------------------------------------------------------------------

// checking a business object's general validity, without using reflection
func (bo *DeviceLinkRequest) IsModelValid() goald.Error {
	if bo.ENTranslation == nil {
		return goald.FuncError("'ENTranslation' is required on 'DeviceLinkRequest'")
	}
	if bo.ENTranslation.GetID() <= 0 {
		return goald.FuncError("'ENTranslation' must reference an existing, persisted business object")
	}
	if bo.ForWho == nil {
		return goald.FuncError("'ForWho' is required on 'DeviceLinkRequest'")
	}
	if bo.ForWho.GetID() <= 0 {
		return goald.FuncError("'ForWho' must reference an existing, persisted business object")
	}
	if !core.InSlice([]string{"User"}, string(bo.ForWho.GetModelName())) {
		return goald.FuncError("Invalid target model for 'ForWho'")
	}
	if len(bo.Users) == 0 {
		return goald.FuncError("'Users' is required on 'DeviceLinkRequest'")
	}
	for _, target := range bo.Users {
		if target.GetID() <= 0 {
			return goald.FuncError("'Users' must reference an existing, persisted business object")
		}
		if !core.InSlice([]string{"User"}, string(target.GetModelName())) {
			return goald.FuncError("Invalid target model for 'Users'")
		}
	}
	if _, isLegitValue := bo.CreatorKind.Values()[bo.CreatorKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceLinkRequest.CreatorKind'", bo.CreatorKind.Val())
	}
	if bo.Model == "" {
		return goald.FuncError("'Model' is mandatory and must have a non-zero value")
	}
	if _, isLegitValue := bo.ModifierKind.Values()[bo.ModifierKind.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceLinkRequest.ModifierKind'", bo.ModifierKind.Val())
	}
	if bo.Serial == "" {
		return goald.FuncError("'Serial' is mandatory and must have a non-zero value")
	}
	if _, isLegitValue := bo.Status.Values()[bo.Status.Val()]; !isLegitValue {
		return goald.FuncError("Invalid value '%d' for 'DeviceLinkRequest.Status'", bo.Status.Val())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Diffing
// ------------------------------------------------------------------------------------------------

// Creates 2 synthetic instances gathering the added and removed relationships
func (bo *DeviceLinkRequest) DiffWith(other goald.IBusinessObject, forLinks map[string]bool) (goald.IBusinessObject, goald.IBusinessObject) {
	added := NewDeviceLinkRequest(bo.ID)
	removed := NewDeviceLinkRequest(bo.ID)

	otherBo := other.(*DeviceLinkRequest)

	if forLinks["Users"] {
		added.Users, removed.Users = goald.DiffBusinessObjectSlices(otherBo.Users, bo.Users, true)
	}

	return added, removed
}

// ------------------------------------------------------------------------------------------------
// Misc utils
// ------------------------------------------------------------------------------------------------

// removing any cycles from the business object, without using reflection
func (bo *DeviceLinkRequest) WithRemovedCycles(visits *goald.CycleVisits) goald.IBusinessObject {
	// this object is already being walked up the path: we're closing a cycle, so we cut it with a bare object
	if visits.IsVisiting(bo) {
		return visits.StubFor(bo)
	}

	// no need to walk again an object that's been fully walked already, e.g. a target shared by several objects
	if visits.IsDone(bo) {
		return bo
	}

	visits.StartVisiting(bo)

	if bo.ENTranslation != nil {
		bo.ENTranslation = bo.ENTranslation.WithRemovedCycles(visits).(*i18n.Translation)
	}
	if bo.ForWho != nil {
		bo.ForWho = bo.ForWho.WithRemovedCycles(visits).(goald.IUser)
	}
	if bo.MainContact != nil {
		bo.MainContact = bo.MainContact.WithRemovedCycles(visits).(goald.IUser)
	}
	for i, target := range bo.Users {
		bo.Users[i] = target.WithRemovedCycles(visits).(goald.IUser)
	}

	visits.EndVisiting(bo)

	return bo
}

// setting the models names on all the business objects associated with this one
func (bo *DeviceLinkRequest) SetModelNames() {
	if bo.ENTranslation != nil {
		bo.ENTranslation.SetModelNames()
	}
	if bo.ForWho != nil {
		bo.ForWho.SetMdl(bo.ForWho.GetModelName())
		bo.ForWho.SetModelNames()
	}
	if bo.MainContact != nil {
		bo.MainContact.SetMdl(bo.MainContact.GetModelName())
		bo.MainContact.SetModelNames()
	}
	for _, target := range bo.Users {
		target.SetMdl(target.GetModelName())
		target.SetModelNames()
	}
}