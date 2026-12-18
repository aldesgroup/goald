// ------------------------------------------------------------------------------------------------
// Here we implement the generic business logic involved in CRUD
// N.B. quick & dirty implems for now
// ------------------------------------------------------------------------------------------------
package goald

import (
	"errors"
	"fmt"
	"slices"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// SearchBusinessObjects searches for business objects based on the given query and search parameter values, and loads them according to the specified loading configuration.
func SearchBusinessObjects(bloCtx BloContext, query IQuery, values ISearchParamValues, loadingConf ILoadingConfig) ([]IBusinessObject, Error) {
	// performing some actions on the query params values before searching
	if err := values.DoBeforeSearch(bloCtx); err != nil {
		return nil, NewErrorC(err, "Could not search for business objects since the query params values got an error")
	}

	// first we need to make sure the query params values are valid
	if err := values.IsModelValid(); err != nil {
		return nil, NewErrorC(err, "Could not search for business objects since the query is not valid")
	}

	// the relevant DAO for the task
	dao := bloCtx.daoFor(query.getSearchedObjectsModel().GetName())

	// doing the search for the business objects in the database
	results, err := dao.ExecSearchQuery(query.getName(), values, bloCtx.bObjCache())
	if err != nil {
		return nil, err
	}

	// performing some actions on the business objects after reading them
	if err := afterLoad(bloCtx, loadingConf, results...); err != nil {
		return nil, NewErrorC(err, "Could not retrieve business objects since the post-load got an error")
	}

	// not much more logic for now
	return results, nil
}

// CreateBusinessObjects creates new business objects in the database
// WARNING: all the business objects must be of the same type (same model), this does not handle polymorphism
func CreateBusinessObjects[BOTYPE IBusinessObject](bloCtx BloContext, bObjs ...BOTYPE) (createErr Error) {
	if len(bObjs) == 0 {
		return nil
	}

	// we know the BOs here are all of the same model
	model := bObjs[0].getModel(bObjs[0])

	// let's start a transaction if none is already started
	beginTransactionHere, errBegin := bloCtx.BeginTransaction(model)
	if errBegin != nil {
		return NewErrorC(errBegin, "Could not create object since a transaction could not be started")
	}

	// let's make sure the transaction is always ended, even if a panic occurs below,
	// so that we never leave a dangling transaction / corrupt the BloContext's tx state;
	// every call to BeginTransaction must be matched by a call to EndTransaction, even when
	// the transaction was started by an outer call (the actual commit happens in the outermost one)
	if beginTransactionHere {
		bloCtx.Trace("New transaction started here!")
	}
	defer func() {
		if r := recover(); r != nil {
			bloCtx.Trace("Recovered from panic while creating object(s): %v", r)
			errEnd := bloCtx.EndTransaction(TechError("Recovered from panic while creating object(s): %v", r))
			panic(errEnd)
		}

		errEnd := bloCtx.EndTransaction(createErr)
		if beginTransactionHere {
			if createErr != nil {
				bloCtx.Trace("Transaction ended here, and rolled back!")
			} else if errEnd == nil {
				bloCtx.Trace("Transaction ended here, and committed!")
			}
		}

		// when the operation has already failed, errEnd just wraps that same error, so we keep the original one
		if errEnd != nil && createErr == nil {
			createErr = NewErrorC(errEnd, "Could not create object since the current transaction could not be terminated")
		}
	}()

	// let's try to create the given entity
	createErr = doCreateBusinessObjects(bloCtx, model, bObjs...)

	return
}

// doCreateBusinessObjects does the actual creation of a new business objects in the database
func doCreateBusinessObjects[BOTYPE IBusinessObject](bloCtx BloContext, model IBusinessObjectModel, bObjs ...BOTYPE) Error {
	if len(bObjs) == 0 {
		return nil
	}

	// we need this type conversion later on, let's do it now since we're iterating over the given business objects anyway
	iBObjs := make([]IBusinessObject, len(bObjs))

	// performing some checks on the given business objects
	for i, bObj := range bObjs {
		// the business object should not have an ID already
		if bObj.GetID() > 0 {
			return FuncError("Could not create object since it already has an ID (%d)", bObj.GetID())
		}

		// do we have stuff to perform on the __BOBJ__ before inserting it ?
		if err := bObj.CheckAndChangeBeforeInsert(bloCtx); err != nil {
			return NewErrorC(err, "Could not create object (of type '%s') since the pre-insert got an error", bObj.GetModelName())
		}

		// check of the validity regarding the model constraints
		if err := bObj.IsModelValid(); err != nil {
			return NewErrorC(err, "Could not create object (of type '%s') since it is not valid regarding its model constraints", bObj.GetModelName())
		}

		// check of "functional / business" validity
		if err := bObj.IsValid(bloCtx); err != nil {
			return NewErrorC(err, "Could not create object (of type '%s') since it is not valid", bObj.GetModelName())
		}

		// let's also keep track of the BO number in the given slice, so that we can

		// setting some tracking info
		bObj.setPreID(i + 1) // used later on for DB ID consolidation
		bObj.setCreation(core.Now())
		bObj.setStatus(BoStatusCREATED)

		// no current principal means no known creator, which is only legit for a principal being created
		if principal := bloCtx.GetCurrentPrincipal(); principal != nil {
			bObj.setCreatedBy(principal.GetID(), principal.GetKind())
		}

		// adding the business object to the interface slice
		iBObjs[i] = bObj
	}

	// we need the DAO for the given BO type here
	dao := bloCtx.daoFor(model.GetName())

	// executing the insert request, which should result in all the BOs getting an ID
	rowToIDMap, errCreate := dao.ExecCreateQuery(iBObjs...)
	if errCreate != nil {
		return NewErrorC(errCreate, "Error while performing insert query for '%s'", dao.getModelName())
	}

	// consolidating the DB IDs back into the business objects
	for _, bObj := range bObjs {
		bObj.setID(rowToIDMap[bObj.GetPreID()])
	}

	// so far, we've just handle the entities' properties and persisted single links; let's now handle the multiple links
	if errLinks := dao.ExecCreateLinksQueries(iBObjs...); errLinks != nil {
		return NewErrorC(errLinks, "Error while performing insert links for '%s'", dao.getModelName())
	}

	// TODO inserting all the links that waited for the current entity to be inserted in DB before getting inserted themselves

	// also, we take the opportunity of creating all the business objects that are linked exclusively
	// to the given business objects (children) if any, in a single transaction
	if err := doCreateDependentBusinessObjects(bloCtx, model, iBObjs...); err != nil {
		return err
	}

	// we have stuff to do after the insertion ? yeah ? really ? let's do it now !
	for _, bObj := range bObjs {
		if err := bObj.ChangeAfterInsert(bloCtx); err != nil {
			return NewErrorC(err, "Could not post-insert object since it got an error")
		}
	}

	// 'guess everything is alrite here
	return nil
}

// doCreateDependentBusinessObjects creates all the business objects that are linked exclusively to the given business objects (children) if any, in a single transaction
func doCreateDependentBusinessObjects(bloCtx BloContext, model IBusinessObjectModel, iBObjs ...IBusinessObject) Error {
	// handling all the children relationships this model of business objects may have, if any
	for _, relationship := range model.getRelationshipsWithRequiredBackref() {
		// gathering all the children, by type - because we may have polymorphic children, and we want to create them in batches of the same type
		childrenByType := make(map[utils.ModelName][]IBusinessObject)

		// iterating over all the given business objects to gather their children for the current relationship
		for _, bObj := range iBObjs {
			if relationship.IsMultiple() {
				// getting the children of this business object for this relationship
				children, errGet := bObj.GetMultipleRelationshipValue(relationship.name)
				if errGet != nil {
					return errGet
				}

				for _, child := range children {

					// making sure the child knows its parent
					child.SetParent(bObj)

					// adding the child to the grouping by type
					childrenByType[child.GetModelName()] = append(childrenByType[child.GetModelName()], child)
				}
			} else {
				// getting the single child of this business object for this relationship
				child, errGet := bObj.GetSingleRelationshipValue(relationship.name)
				if errGet != nil {
					return errGet
				}

				// adding the single child to the grouping by type if it exists
				if !IsNilBO(child) {

					// making sure the child knows its parent
					child.SetParent(bObj)

					// adding the child to the grouping by type
					childrenByType[child.GetModelName()] = append(childrenByType[child.GetModelName()], child)
				}
			}
		}

		// creating the children, by type
		for childType, children := range childrenByType {
			childModel := modelFor(childType, true)
			if err := doCreateBusinessObjects(bloCtx, childModel, children...); err != nil {
				return NewErrorC(err, "Could not create child objects for relationship '%s.%s'", model.GetName(), relationship.name)
			}
		}
	}

	return nil
}

// ReadBusinessObjects reads the specified business objects from the database according to the given loading configuration.
func ReadBusinessObjects[BOTYPE IBusinessObject](bloCtx BloContext, loadingConf ILoadingConfig, bObjs ...BOTYPE) Error {
	// logObjs(bloCtx, bObjs, "Reading business objects with loading config: %s", loadingConf.ToString())

	// first, caching the business objects, whilst computing the IDs mapped by their model
	allBObjIDs := bloCtx.bObjCache().AddAndGetIDs(bObjs)

	// then dealing with all the business objects of the same model
	for modelName, bObjIDs := range allBObjIDs {
		// sorting the IDs, that should help the queries to be more efficient
		slices.SortFunc(bObjIDs, func(a, b any) int {
			return core.IfThenElse(a.(BObjID) < b.(BObjID), -1, 1)
		})

		// the DAO for the current model
		dao := bloCtx.daoFor(modelName)

		// logIDs(bloCtx, bObjIDs, "Reading in DB '%s' instances with IDs", modelName)

		// calling the right DAO method
		if errRead := dao.ExecReadQuery(bObjIDs, bloCtx.bObjCache()); errRead != nil {
			return NewErrorC(errRead, "Error while performing read query for '%s'", dao.getModelName())
		}

		// checking if all the business objects were read
		for _, bObjID := range bObjIDs {
			bObj := bloCtx.bObjCache().Get(modelName, bObjID.(BObjID))
			if bObj == nil || bObj.GetCreation() == nil {
				return funcErrorC(ErrBoNotFound, "Business object '%s' with ID %d was not found in the database", modelName, bObjID)
			}
		}
	}

	// performing some actions on the business objects after reading them
	if err := afterLoad(bloCtx, loadingConf, bObjs...); err != nil {
		return NewErrorC(err, "Could not read business objects since the post-load got an error")
	}

	return nil
}

// afterLoad performs some actions on the business objects after reading them
func afterLoad[BOTYPE IBusinessObject](bloCtx BloContext, loadingConf ILoadingConfig, bObjs ...BOTYPE) Error {
	// now, loading some relationships, if the loading config requires it
	if err := ReadRelationships(bloCtx, loadingConf, bObjs...); err != nil {
		return NewErrorC(err, "Could not read business objects' relationships")
	}

	// we check that this entity can be read, given the context, and maybe do some changes
	for _, bObj := range bObjs {
		if err := bObj.CheckAndChangeAfterRead(bloCtx); err != nil {
			return NewErrorC(err, "Error while checking and changing after read for business object '%s' with ID %d", bObj.GetModelName(), bObj.GetID())
		}
	}

	return nil
}

// ReadRelationships reads the relationships of the given business objects, according to the given loading configuration
func ReadRelationships[BOTYPE IBusinessObject](bloCtx BloContext, loadingConf ILoadingConfig, bObjs ...BOTYPE) Error {
	// no loading config, so nothing to do
	if loadingConf == nil {
		return nil
	}

	// we got some relationships to load, according to the loading configuration
	if len(loadingConf.getRelationshipsToLoad()) > 0 {
		// first, caching the business objects, whilst computing the IDs mapped by their model
		allBObjIDs := bloCtx.bObjCache().AddAndGetIDs(bObjs)

		// reading the relationships of the given business objects, according to the given loading configuration
		for _, subLoadingConf := range loadingConf.getRelationshipsToLoad() {
			// the relationship concerned by this loading config
			relationship := subLoadingConf.getCurrentRelationship()

			// all the objects that will be loaded for this relationship, whatever their model
			allLoadedTargets := []IBusinessObject{}

			// if the relationship is single & directly persisted in the source business objects, then
			// we don't need to query for the targets' IDs, we already have them in the source business objects, so we can just read the targets directly
			if !relationship.IsMultiple() && relationship.isDirectlyPersisted() {
				// gathering all the targets of this relationship, for the given business objects
				for _, bObj := range bObjs {
					target, errGet := bObj.GetSingleRelationshipValue(relationship.GetName())
					if errGet != nil {
						return NewErrorC(errGet, "Could not get single relationship value for '%s'", relationship.GetName())
					}
					if !IsNilBO(target) {
						allLoadedTargets = append(allLoadedTargets, target)
					}
				}

			} else {

				// then dealing with all the business objects of the same model
				for modelName, bObjIDs := range allBObjIDs {

					// this relationship is either multi-valued, or not directly persisted (i.e. a backref),
					// so the relationship's *owner* DAO is the one that knows how to read it
					dao := bloCtx.daoFor(modelName)

					// retrieving the "empty" target business objects (ID - and model, for polymorphic targets - only)
					targets, errRead := dao.ExecReadRelationshipQuery(bObjIDs, relationship.GetName(), bloCtx.bObjCache())
					if errRead != nil {
						return NewErrorC(errRead, "Could not read relationship '%s.%s'", relationship.owner.GetName(), relationship.GetName())
					}

					allLoadedTargets = append(allLoadedTargets, targets...)
				}
			}

			// now, we just have to "read" these target objects, and maybe some of their relationships as well
			if err := ReadBusinessObjects(bloCtx, subLoadingConf, allLoadedTargets...); err != nil {
				return err
			}
		}
	}

	// now, we can flag all the relationships as loaded for the source business objects
	for _, bObj := range bObjs {
		bObj.setLoaded(loadingConf.getLoadedRelationships())
	}

	return nil
}

// UpdateBusinessObjects updates existing business objects in the database
// WARNING: all the business objects must be of the same type (same model), this does not handle polymorphism
func UpdateBusinessObjects[BOTYPE IBusinessObject](bloCtx BloContext, bObjs ...BOTYPE) (updateErr Error) {
	if len(bObjs) == 0 {
		return nil
	}

	// we know the BOs here are all of the same model
	model := bObjs[0].getModel(bObjs[0])

	// let's start a transaction if none is already started
	beginTransactionHere, errBegin := bloCtx.BeginTransaction(model)
	if errBegin != nil {
		return NewErrorC(errBegin, "Could not update object since a transaction could not be started")
	}

	// let's make sure the transaction is always ended, even if a panic occurs below,
	// so that we never leave a dangling transaction / corrupt the BloContext's tx state;
	// every call to BeginTransaction must be matched by a call to EndTransaction, even when
	// the transaction was started by an outer call (the actual commit happens in the outermost one)
	if beginTransactionHere {
		bloCtx.Trace("New transaction started here!")
	}
	defer func() {
		if r := recover(); r != nil {
			if bloCtx.IsTraceEnabled() {
				bloCtx.Trace(fmt.Sprintf("Recovered from panic while updating object(s): %v", r))
			}
			errEnd := bloCtx.EndTransaction(TechError("Recovered from panic while updating object(s): %v", r))
			panic(errEnd)
		}

		errEnd := bloCtx.EndTransaction(updateErr)
		if beginTransactionHere {
			if updateErr != nil {
				bloCtx.Trace("Transaction ended here, and rolled back!")
			} else if errEnd == nil {
				bloCtx.Trace("Transaction ended here, and committed!")
			}
		}

		// when the operation has already failed, errEnd just wraps that same error, so we keep the original one
		if errEnd != nil && updateErr == nil {
			updateErr = NewErrorC(errEnd, "Could not update object since the current transaction could not be terminated")
		}
	}()

	// let's try to update the given entity
	updateErr = doUpdateBusinessObjects(bloCtx, model, bObjs...)

	return
}

// doUpdateBusinessObjects does the actual update of existing business objects in the database
func doUpdateBusinessObjects[BOTYPE IBusinessObject](bloCtx BloContext, model IBusinessObjectModel, bObjs ...BOTYPE) Error {
	if len(bObjs) == 0 {
		return nil
	}

	// preparing to retrieve the current versions of the BOs from the DB
	bObjsInDB, loadingConf, err := duplicateBOsWithLoading(model, bObjs)
	if err != nil {
		return err
	}

	// actually reading the current versions of the BOs
	if err := ReadBusinessObjects(bloCtx, loadingConf, bObjsInDB...); err != nil {
		return err
	}

	// we need this type conversion later on, let's do it now since we're iterating over the given business objects anyway
	iBObjs := make([]IBusinessObject, len(bObjs))

	// now, doing a bit of work on the given BOs, thanks to what we just read from the DB
	for i, updated := range bObjs {
		// the current version of the BO in the DB
		instore := bObjsInDB[i]

		// // if it was deleted, we cannot update it from this method (to recover it, for instance), unless we're an admin
		// if instore.GetEntityStatus() == EntityStatusDELETED && !biContext.GetCurrentUser().IsAdmin() {
		// 	return NewErrC(err, "Could not update entity '%s' because it is deleted", ToEntityFullReference(updated))
		// }

		// we make sure the updated entity bears the right Error { info, to avoid corruption from the outside
		updated.setCreation(instore.GetCreation())
		updated.setCreatedBy(instore.GetCreatedByID(), instore.GetCreatorKind())

		// can we update this entity ? does it need any changes before the update ?
		if err := updated.CheckAndChangeBeforeUpdate(bloCtx, instore); err != nil {
			return NewErrorC(err, "Could not update entity '%s' because this update is not allowed", KeyFor(updated))
		}

		// check of validity constraints put on the corresponding schema
		if err := updated.IsModelValid(); err != nil {
			return NewErrorC(err, "Could not update entity '%s' since it is not valid", KeyFor(updated))
		}

		// check of "functional / business" validity
		if err := updated.IsValid(bloCtx); err != nil {
			return NewErrorC(err, "Could not update entity '%s' since it is not valid", KeyFor(updated))
		}

		// updating some tracking info
		updated.setModification(core.Now())
		updated.setStatus(BoStatusUPDATED)
		updated.setModifiedBy(bloCtx.GetCurrentPrincipal().GetID(), bloCtx.GetCurrentPrincipal().GetKind())

		// // updating the hash, if required
		// if updated.IsHashed() {
		// 	updated.setHash(GetHash(updated))
		// }

		// adding the business object to the interface slice
		iBObjs[i] = updated
	}

	// we need the DAO for the given BO type here
	dao := bloCtx.daoFor(model.GetName())

	// pushing the business objects into the DB !
	if err := dao.ExecUpdateQuery(iBObjs...); err != nil {
		return NewErrorC(err, "Could not update the '%s' instances because of a problem with the DB", model.GetName())
	}

	// now, handling the links
	if err := doUpdateBusinessObjectLinks(dao, bObjs, bObjsInDB, loadingConf); err != nil {
		return NewErrorC(err, "Could not update the '%s' instances' links because of a problem with the DB", model.GetName())
	}

	// now doing some work on the given BOs, after the update
	for _, bObj := range bObjs {
		// we have stuff to do after the update ? yeah ? really ? let's do it now !
		if err := bObj.ChangeAfterUpdate(bloCtx); err != nil {
			return NewErrorC(err, "Could not post-update '%s' because it got an error", KeyFor(bObj))
		}

		// // tracking the diffs brought to the entity through this update
		// if updated.IsDiffed() {
		// 	go trackDiffs(biContext, instore, updated)
		// }
	}

	// no problem updating, so returning
	return nil

}

// doUpdateBusinessObjectLinks updates the links for the given business objects by computing the differences
// with their counterparts in the database and executing the necessary add and remove link queries.
func doUpdateBusinessObjectLinks[BOTYPE IBusinessObject](dao IBusinessObjectDAO, bObjs []BOTYPE, bObjsInDB []BOTYPE, loadingConf ILoadingConfig) Error {
	// synthetic BOs bearing links to add to / remove from the DB
	bObjsWithLinksToAdd := make([]IBusinessObject, 0)
	bObjsWithLinksToRemove := make([]IBusinessObject, 0)

	// a map to flag which links to operate on
	forLinks := map[string]bool{}
	for _, loadedLink := range loadingConf.getLoadedRelationships() {
		forLinks[string(loadedLink)] = true
	}

	// handling the links for each business object
	for i, bObj := range bObjs {
		// computing the links to add and remove, and making them borne by synthetic BOs
		boWithLinksToAdd, boWithLinksToRemove := bObj.DiffWith(bObjsInDB[i], forLinks)

		// appending the synthetic BOs to the respective slices
		bObjsWithLinksToAdd = append(bObjsWithLinksToAdd, boWithLinksToAdd)
		bObjsWithLinksToRemove = append(bObjsWithLinksToRemove, boWithLinksToRemove)
	}

	// removing the links
	if err := dao.ExecDeleteLinksQueries(bObjsWithLinksToRemove...); err != nil {
		return NewErrorC(err, "Could not remove the links for the business objects")
	}

	// adding the links
	if err := dao.ExecCreateLinksQueries(bObjsWithLinksToAdd...); err != nil {
		return NewErrorC(err, "Could not add the links for the business objects")
	}

	return nil
}

// ----------------------------------------------------------------------------
// Derived CRUD functions
// ----------------------------------------------------------------------------

// SearchBusinessObject searches for a single business object matching the given query and search parameters.
// func SearchBusinessObject(bloCtx BloContext, query IQuery, values ISearchParamValues, loadingConf ILoadingConfig) (IBusinessObject, Error) {
func SearchBusinessObject(bloCtx BloContext, query IQuery, values ISearchParamValues, loadingConf ILoadingConfig) (IBusinessObject, Error) {
	// Searching the company in the DB
	// result, errSearch := SearchBusinessObjects(bloCtx, query, values, loadingConf)
	result, errSearch := SearchBusinessObjects(bloCtx, query, values, loadingConf)
	if errSearch != nil {
		return nil, errSearch
	}

	// This should not happen
	if len(result) > 1 {
		return nil, TechError("Multiple instances found for the given query")
	}

	// If 1 BO found, return it
	if len(result) == 1 {
		return result[0], nil
	}

	// If no BO found, return nil
	return nil, nil
}

// CreateOrGet tries to create the given business object, and if it already exists (duplicate entry), it returns the existing one based on the search query and values.
// The query and its values MUST be able to uniquely identify the existing business object in case of a duplicate entry.
// func CreateOrGet(bloCtx BloContext, bObj IBusinessObject, query IQuery, values ISearchParamValues, loadingConf ILoadingConfig) (IBusinessObject, Error) {
func CreateOrGet(bloCtx BloContext, bObj IBusinessObject, query IQuery, values ISearchParamValues, loadingConfig ILoadingConfig) (IBusinessObject, Error) {
	modelName := string(bObj.GetModelName())

	// trying to create the business object if it doesn't already exist
	bloCtx.Debug("Trying to create a new " + modelName)
	errCreate := CreateBusinessObjects(bloCtx, bObj)

	// no error? it means the business object was successfully created, so we can just return it
	if errCreate == nil {
		bloCtx.Debug("Successfully created a new " + modelName)
		return bObj, nil
	}

	// if we have a duplicate here, we just return the existing business object, using the search query & query values
	if errors.Is(errCreate, DbErrorDUPLICATExENTRY) {
		bloCtx.Debug("Duplicate entry for " + modelName + ", fetching existing one")
		// existing, errSearch := SearchBusinessObject(bloCtx, query, values, loadingConf)
		existing, errSearch := SearchBusinessObject(bloCtx, query, values, loadingConfig)
		if errSearch != nil {
			bloCtx.Error(false, "Failed to search for existing "+modelName+": %v", errSearch)
			return nil, errSearch
		}

		// nothing found: the duplicate was on another unique key than the one the query covers, or the row got deleted since
		if existing == nil {
			bloCtx.Error(false, "No existing "+modelName+" found for duplicate entry")
			return nil, errCreate
		}

		bloCtx.Debug("Found existing " + modelName + " for duplicate entry")
		return existing, nil
	}

	// any other error should be returned as is
	bloCtx.Error(false, "Failed to create a new "+modelName+": "+errCreate.Error())
	return nil, errCreate
}

// ----------------------------------------------------------------------------
// NOTE: code below is untested, and unwanted for now
// ----------------------------------------------------------------------------

// // UpsertBusinessObjects inserts the given business objects, or updates the already existing ones: a business object already
// // exists if the DB has one with the same values for the given properties, which must be a unique key of the model - either a
// // UNIQUE property, or a unique combination of properties.
// // WARNING: all the business objects must be of the same type (same model), this does not handle polymorphism
// // WARNING: the multi-valued relationships and the dependent children are not handled yet, and neither are the post-insert /
// // post-update hooks, since we can't tell which of the two happened
// func UpsertBusinessObjects[BOTYPE IBusinessObject](bloCtx BloContext, uniqueKey []IBusinessObjectProperty, bObjs ...BOTYPE) (upsertErr Error) {
// 	if len(bObjs) == 0 {
// 		return nil
// 	}

// 	// we know the BOs here are all of the same model
// 	model := bObjs[0].getModel(bObjs[0])

// 	// let's start a transaction if none is already started
// 	beginTransactionHere, errBegin := bloCtx.BeginTransaction(model)
// 	if errBegin != nil {
// 		return ErrorC(errBegin, "Could not upsert object since a transaction could not be started")
// 	}

// 	// let's make sure the transaction is always ended, even if a panic occurs below,
// 	// so that we never leave a dangling transaction / corrupt the BloContext's tx state
// 	if beginTransactionHere {
// 		bloCtx.Trace("New transaction started here!")
// 		defer func() {
// 			if r := recover(); r != nil {
// 				bloCtx.Trace("Recovered from panic while upserting object(s): %v", r)
// 				errEnd := bloCtx.EndTransaction(Error("Recovered from panic while upserting object(s): %v", r))
// 				panic(errEnd)
// 			}

// 			if errEnd := bloCtx.EndTransaction(upsertErr); errEnd != nil {
// 				upsertErr = ErrorC(errEnd, "Could not upsert object since the current transaction could not be terminated")
// 			} else {
// 				bloCtx.Trace("Transaction ended here!")
// 			}
// 		}()
// 	}

// 	// let's try to upsert the given entity
// 	upsertErr = doUpsertBusinessObjects(bloCtx, model, uniqueKey, bObjs...)

// 	return
// }

// // doUpsertBusinessObjects does the actual insert or update of business objects in the database
// func doUpsertBusinessObjects[BOTYPE IBusinessObject](bloCtx BloContext, model IBusinessObjectModel, uniqueKey []IBusinessObjectProperty, bObjs ...BOTYPE) Error {
// 	if len(bObjs) == 0 {
// 		return nil
// 	}

// 	// the unique key is what tells the DB whether a business object already exists
// 	conflictColumns, errKey := getUniqueKeyColumns(model, uniqueKey)
// 	if errKey != nil {
// 		return ErrorC(errKey, "Could not upsert '%s' objects", model.GetName())
// 	}

// 	// refusing what we can't persist yet, rather than silently ignoring it
// 	if len(model.getRelationshipsWithRequiredBackref()) > 0 {
// 		return Error("Could not upsert '%s' objects since they have dependent children", model.GetName())
// 	}
// 	for _, relationship := range core.GetSortedValues(model.getRelationships()) {
// 		if !relationship.IsMultiple() {
// 			continue
// 		}
// 		for _, bObj := range bObjs {
// 			targets, errGet := bObj.GetMultipleRelationshipValue(relationship.GetName())
// 			if errGet != nil {
// 				return errGet
// 			}
// 			if len(targets) > 0 {
// 				return Error("Could not upsert '%s' objects since '%s' is a multi-valued relationship with values", model.GetName(), relationship.GetName())
// 			}
// 		}
// 	}

// 	// we need this type conversion later on, let's do it now since we're iterating over the given business objects anyway
// 	iBObjs := make([]IBusinessObject, len(bObjs))

// 	// performing some checks on the given business objects
// 	for i, bObj := range bObjs {
// 		// the business object should not have an ID already, since the unique key is what identifies it here
// 		if bObj.GetID() > 0 {
// 			return Error("Could not upsert object since it already has an ID (%d)", bObj.GetID())
// 		}

// 		// do we have stuff to perform on the business object before inserting it ?
// 		if err := bObj.CheckAndChangeBeforeInsert(bloCtx); err != nil {
// 			return ErrorC(err, "Could not upsert object since the pre-insert got an error")
// 		}

// 		// check of the validity regarding the model constraints
// 		if err := bObj.IsModelValid(); err != nil {
// 			return ErrorC(err, "Could not upsert object since it is not valid regarding its model constraints")
// 		}

// 		// check of "functional / business" validity
// 		if err := bObj.IsValid(bloCtx); err != nil {
// 			return ErrorC(err, "Could not upsert object since it is not valid")
// 		}

// 		// setting some tracking info; the modification is set as well, as it's what an update will need
// 		creation := core.Now()
// 		modification := *creation
// 		bObj.setPreID(i + 1) // used later on for DB ID consolidation
// 		bObj.setCreation(creation)
// 		bObj.setModification(&modification)

// 		// adding the business object to the interface slice
// 		iBObjs[i] = bObj
// 	}

// 	// we need the DAO for the given BO type here
// 	dao := bloCtx.daoFor(model.GetName())

// 	// executing the upsert request, which should result in all the BOs getting an ID
// 	rowToUpsertedMap, errUpsert := dao.ExecUpsertQuery(conflictColumns, iBObjs...)
// 	if errUpsert != nil {
// 		return ErrorC(errUpsert, "Error while performing upsert query for '%s'", dao.getModelName())
// 	}

// 	// consolidating what the DB holds back into the business objects
// 	for _, bObj := range bObjs {
// 		upserted, found := rowToUpsertedMap[bObj.GetPreID()]
// 		if !found {
// 			return Error("Could not find the row of the upserted '%s' object with pre-ID %d", model.GetName(), bObj.GetPreID())
// 		}

// 		bObj.setID(upserted.ID)
// 		bObj.setCreation(upserted.Creation) // not the one set above if the row already existed
// 	}

// 	return nil
// }
