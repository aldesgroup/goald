// ------------------------------------------------------------------------------------------------
// Here is the common code for writing business objects
// ------------------------------------------------------------------------------------------------
package goald

import (
	"fmt"
	"time"

	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Interface for all the business objects - All the generic functions will rely on this
// ------------------------------------------------------------------------------------------------

type IBusinessObject interface {
	// identification
	GetID() BObjID                       // returning the business object's ID
	setID(BObjID)                        // setting the business object's ID
	GetStatus() BoStatus                 // returning the business object's status
	setStatus(BoStatus)                  // setting the business object's status
	GetCreation() *time.Time             // returning the business object's creation timestamp
	setCreation(*time.Time)              // setting the business object's creation timestamp
	GetCreatedByID() BObjID              // returning the ID of the principal who created the business object
	GetCreatorKind() PrincipalKind       // returning the kind of the principal who created the business object
	setCreatedBy(BObjID, PrincipalKind)  // setting the ID and kind of the principal who created the business object
	GetCreator() string                  // returning the business object's creator as a string
	setCreator(string)                   // setting the business object's creator as a string
	GetModification() *time.Time         // returning the business object's modification timestamp
	setModification(*time.Time)          // setting the business object's modification timestamp
	GetModifiedByID() BObjID             // returning the ID of the principal who last modified the business object
	GetModifierKind() PrincipalKind      // returning the kind of the principal who last modified the business object
	setModifiedBy(BObjID, PrincipalKind) // setting the ID and kind of the principal who last modified the business object
	GetModifier() string                 // returning the business object's last modifier
	setModifier(string)                  // setting the business object's last modifier
	GetPreID() int                       // returning the business object's pre-insert ID
	setPreID(int)                        // setting the business object's pre-insert ID
	getKey() boKey                       // returning the business object's key
	setKey(boKey)                        // setting the business object's key
	SetParent(parent IBusinessObject)    // setting the business object's parent, if it has one
	SetMdl(utils.ModelName)              // setting the business object's model name

	// business logic
	HasLoaded(*Relationship) bool                                                // returning whether the relationship has been loaded
	CheckAndChangeBeforeInsert(BloContext) Error                                 // performing any necessary changes before inserting the business object into the database
	IsValid(BloContext) Error                                                    // checking the business object's validity according to the business logic
	ChangeAfterInsert(BloContext) Error                                          // performing any necessary changes after inserting the business object into the database
	CheckAndChangeAfterRead(bloCtx BloContext) Error                             // performing any necessary checks and changes after reading the business object from the database
	CheckAndChangeBeforeUpdate(bloCtx BloContext, instore IBusinessObject) Error // performing any necessary checks and changes before updating the business object in the database
	ChangeAfterUpdate(bloCtx BloContext) Error                                   // performing any necessary changes after updating the business object in the database

	// utilities for accessing properties and relationships without using reflection
	GetModelName() utils.ModelName                                                        // returning the name of the business object's model
	IsNil() bool                                                                          // returning whether the business object is a nil pointer, which a nil check on the interface can't tell
	Duplicate(mode DuplicationMode, keepIDs bool, optCache ...*BObjCache) IBusinessObject // returning a copy of the business object, optionally including fields and relationships
	GetValueAsString(string) string                                                       // returning a BO's field's value, given the field's name
	SetValueAsString(string, string) Error                                                // setting a BO's field's value, given the field's name
	SetRelationshipValue(relName string, value IBusinessObject) Error                     // setting a single-valued relationship's target, given the relationship's name - without using reflection
	AddRelationshipValue(relName string, value IBusinessObject) Error                     // appending a target to a multi-valued relationship, given the relationship's name - without using reflection
	ClearRelationshipValue(relName string) Error                                          // resetting a multi-valued relationship to an empty slice, given the relationship's name - without using reflection
	GetSingleRelationshipValue(relName string) (IBusinessObject, Error)                   // returning the target of a single-valued relationship, given the relationship's name - without using reflection
	GetMultipleRelationshipValue(relName string) ([]IBusinessObject, Error)               // returning the targets of a multi-valued relationship, given the relationship's name - without using reflection
	IsModelValid() Error                                                                  // checking a business object's general validity - without using reflection
	WithRemovedCycles(visits *CycleVisits) IBusinessObject                                // removing any cycles from the business object, without using reflection, cutting only the edges that lead back to an object being walked
	SetModelNames()                                                                       // setting the model names for the polymorphic business objects associated with this one

	// work with other BOs
	DiffWith(other IBusinessObject, forLinks map[string]bool) (IBusinessObject, IBusinessObject) // creates 2 synthetic instances gathering the added and removed relationships

	// technical stuff
	getModel(this IBusinessObject) IBusinessObjectModel // returning the business object's model
	setLoaded(loadedRelationships)                      // setting the business object's loaded relationships
	getLoaded() loadedRelationships                     // returning the business object's loaded relationships
}

// ------------------------------------------------------------------------------------------------
// Common implementation for business objects - Should be part of any BO's inheritance
// ------------------------------------------------------------------------------------------------

type BObjID int64

type boKey struct {
	id  BObjID
	mdl utils.ModelName
}

type BusinessObject struct {
	// properties common to all business objects
	ID           BObjID              `json:"id,omitempty"           io:"o*" desc:"The unique identifier of this %s"`
	Mdl          utils.ModelName     `json:"mdl,omitempty"          io:"in" desc:"The name of the %s's model, sometimes used to resolve polymorphic relationships"`
	Status       BoStatus            `json:"status,omitempty"       io:"o*" desc:"The status of this %s"`
	Loaded       loadedRelationships `json:"loaded,omitempty"       io:"o*" desc:"The direct relationships that have been loaded for this %s"`
	Creation     *time.Time          `json:"creation,omitempty"     io:"o*" desc:"The creation timestamp of this %s"`
	CreatedByID  BObjID              `json:"createdById,omitempty"  io:"o*" desc:"The ID of the principal who created this %s"`
	CreatorKind  PrincipalKind       `json:"creatorKind,omitempty"  io:"o*" desc:"The kind of the principal who created this %s"`
	Creator      string              `json:"creator,omitempty"      io:"o*" desc:"The principal who created this %s"`
	Modification *time.Time          `json:"modification,omitempty" io:"o*" desc:"The modification timestamp of this %s"`
	ModifiedByID BObjID              `json:"modifiedById,omitempty" io:"o*" desc:"The ID of the principal who last modified this %s"`
	ModifierKind PrincipalKind       `json:"modifierKind,omitempty" io:"o*" desc:"The kind of the principal who last modified this %s"`
	Modifier     string              `json:"modifier,omitempty"     io:"o*" desc:"The principal who last modified this %s"`
	preID        int                 `json:"-"                      io:"o*" desc:"A temporary identifier in lists of '%s' instances"`

	// technical stuff
	model IBusinessObjectModel
	key   boKey
}

var _ IBusinessObject = (*BusinessObject)(nil)

// Basic accessors
func (thisBO *BusinessObject) GetID() BObjID                   { return thisBO.ID }
func (thisBO *BusinessObject) setID(id BObjID)                 { thisBO.ID = id }
func (thisBO *BusinessObject) GetStatus() BoStatus             { return thisBO.Status }
func (thisBO *BusinessObject) setStatus(status BoStatus)       { thisBO.Status = status }
func (thisBO *BusinessObject) GetCreation() *time.Time         { return thisBO.Creation }
func (thisBO *BusinessObject) setCreation(creation *time.Time) { thisBO.Creation = creation }
func (thisBO *BusinessObject) GetCreatedByID() BObjID          { return thisBO.CreatedByID }
func (thisBO *BusinessObject) GetCreatorKind() PrincipalKind   { return thisBO.CreatorKind }
func (thisBO *BusinessObject) setCreatedBy(id BObjID, kind PrincipalKind) {
	thisBO.CreatedByID, thisBO.CreatorKind = id, kind
}
func (thisBO *BusinessObject) GetCreator() string               { return thisBO.Creator }
func (thisBO *BusinessObject) setCreator(creator string)        { thisBO.Creator = creator }
func (thisBO *BusinessObject) GetModification() *time.Time      { return thisBO.Modification }
func (thisBO *BusinessObject) setModification(modif *time.Time) { thisBO.Modification = modif }
func (thisBO *BusinessObject) GetModifiedByID() BObjID          { return thisBO.ModifiedByID }
func (thisBO *BusinessObject) GetModifierKind() PrincipalKind   { return thisBO.ModifierKind }
func (thisBO *BusinessObject) setModifiedBy(id BObjID, kind PrincipalKind) {
	thisBO.ModifiedByID, thisBO.ModifierKind = id, kind
}
func (thisBO *BusinessObject) GetModifier() string              { return thisBO.Modifier }
func (thisBO *BusinessObject) setModifier(modifier string)      { thisBO.Modifier = modifier }
func (thisBO *BusinessObject) GetPreID() int                    { return thisBO.preID }
func (thisBO *BusinessObject) setPreID(preID int)               { thisBO.preID = preID }
func (thisBO *BusinessObject) getKey() boKey                    { return thisBO.key }
func (thisBO *BusinessObject) setKey(key boKey)                 { thisBO.key = key }
func (thisBO *BusinessObject) SetParent(parent IBusinessObject) { panic("unimplemented") }
func (thisBO *BusinessObject) SetMdl(mdl utils.ModelName)       { thisBO.Mdl = mdl }

// Triggers - default implems
func (thisBO *BusinessObject) HasLoaded(rel *Relationship) bool { return thisBO.Loaded.has(rel) }
func (thisBO *BusinessObject) CheckAndChangeBeforeInsert(bloCtx BloContext) Error {
	principal := bloCtx.GetCurrentPrincipal()
	if principal == nil {
		return FuncError("No current principal found")
	}
	return TechError("By default, principal '%s' cannot insert this business object. To allow it, "+
		"override this method for your business object or one of its ancestors", principal.GetLabel())
}
func (thisBO *BusinessObject) IsValid(BloContext) Error           { return nil }
func (thisBO *BusinessObject) ChangeAfterInsert(BloContext) Error { return nil }
func (thisBO *BusinessObject) CheckAndChangeAfterRead(bloCtx BloContext) Error {
	principal := bloCtx.GetCurrentPrincipal()
	if principal == nil {
		return FuncError("No current principal found")
	}
	return TechError("By default, principal '%s' cannot read this business object. To allow it, "+
		"override this method for your business object or one of its ancestors", principal.GetLabel())
}
func (thisBO *BusinessObject) CheckAndChangeBeforeUpdate(bloCtx BloContext, instore IBusinessObject) Error {
	principal := bloCtx.GetCurrentPrincipal()
	if principal == nil {
		return FuncError("No current principal found")
	}
	return TechError("By default, principal '%s' cannot update this business object. To allow it, "+
		"override this method for your business object or one of its ancestors", principal.GetLabel())
}
func (thisBO *BusinessObject) ChangeAfterUpdate(bloCtx BloContext) Error { return nil }

// Utilities - default implems
func (thisBO *BusinessObject) GetModelName() utils.ModelName { panic("unimplemented") }
func (thisBO *BusinessObject) IsNil() bool                   { return thisBO == nil }
func (thisBO *BusinessObject) Duplicate(mode DuplicationMode, keepIDs bool, optCache ...*BObjCache) IBusinessObject {
	panic("unimplemented")
}
func (thisBO *BusinessObject) GetValueAsString(string) string        { panic("unimplemented") }
func (thisBO *BusinessObject) SetValueAsString(string, string) Error { panic("unimplemented") }
func (thisBO *BusinessObject) SetRelationshipValue(relName string, value IBusinessObject) Error {
	panic("unimplemented")
}
func (thisBO *BusinessObject) AddRelationshipValue(relName string, value IBusinessObject) Error {
	panic("unimplemented")
}
func (thisBO *BusinessObject) ClearRelationshipValue(relName string) Error {
	panic("unimplemented")
}
func (thisBO *BusinessObject) GetSingleRelationshipValue(relName string) (IBusinessObject, Error) {
	panic("unimplemented")
}
func (thisBO *BusinessObject) GetMultipleRelationshipValue(relName string) ([]IBusinessObject, Error) {
	panic("unimplemented")
}
func (thisBO *BusinessObject) IsModelValid() Error                            { panic("unimplemented") }
func (thisBO *BusinessObject) WithRemovedCycles(*CycleVisits) IBusinessObject { panic("unimplemented") }
func (thisBO *BusinessObject) SetModelNames()                                 { panic("unimplemented") }

// Working with other BOs - default implems
func (thisBO *BusinessObject) DiffWith(other IBusinessObject, forLinks map[string]bool) (IBusinessObject, IBusinessObject) {
	panic("unimplemented")
}

// Technical stuff
func (thisBO *BusinessObject) setLoaded(loaded loadedRelationships) { thisBO.Loaded = loaded }
func (thisBO *BusinessObject) getLoaded() loadedRelationships       { return thisBO.Loaded }

// ------------------------------------------------------------------------------------------------
// Special accessors
// ------------------------------------------------------------------------------------------------

func (thisBO *BusinessObject) getModel(this IBusinessObject) IBusinessObjectModel {
	// the cached model can be stale when the embedded BusinessObject is shared by a wrapping type
	// (e.g. CurrentUser embeds User), hence the name check
	if thisBO.model == nil || thisBO.model.GetName() != this.GetModelName() {
		thisBO.model = modelFor(this.GetModelName(), true)
	}

	return thisBO.model
}

// ------------------------------------------------------------------------------------------------
// Modelling enum types
// ------------------------------------------------------------------------------------------------

// IEnum must be implemented by every enum type
type IEnum interface {
	fmt.Stringer            // each enum value has a default label
	Val() int               // each enum value has an integer value
	Values() map[int]string // each enum has a set of values associated with labels
}

// ------------------------------------------------------------------------------------------------
// Utils
// ------------------------------------------------------------------------------------------------

func KeyFor(bo IBusinessObject) boKey {
	if bo.getKey().id == 0 {
		if bo.GetID() == 0 {
			panic("cannot generate key for business object with no ID")
		}

		bo.setKey(boKey{id: bo.GetID(), mdl: bo.GetModelName()})
	}

	return bo.getKey()
}

func (key boKey) String() string {
	return fmt.Sprintf("%s-%d", key.mdl, key.id)
}
