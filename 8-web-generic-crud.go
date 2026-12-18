// ------------------------------------------------------------------------------------------------
// Here we implement some generic request handlers involved in CRUD
// N.B. quick & dirty implems for now
// ------------------------------------------------------------------------------------------------
package goald

import (
	"errors"
	"fmt"
	"strconv"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/hstatus"
)

// ------------------------------------------------------------------------------------------------
// Helper structs
// ------------------------------------------------------------------------------------------------

type endpointSet struct {
	endpoints []iEndpoint
}

type endpointInSet interface {
	setCalledFromWebApp()
	setCalledFromNativeApp()
}

func (es *endpointSet) add(ep iEndpoint) {
	es.endpoints = append(es.endpoints, ep)
}

func (es *endpointSet) SetAdminOnly() *endpointSet {
	for _, ep := range es.endpoints {
		ep.SetAdminOnly()
	}
	return es
}

func (es *endpointSet) SetCalledFromWebApp() *endpointSet {
	for _, ep := range es.endpoints {
		ep.(endpointInSet).setCalledFromWebApp()
	}
	return es
}

func (es *endpointSet) SetCalledFromNativeApp() *endpointSet {
	for _, ep := range es.endpoints {
		ep.(endpointInSet).setCalledFromNativeApp()
	}
	return es
}

type crudOptions struct {
	epGroup          *EndpointGroup
	withList         bool
	readLoadingCfg   LoadingConfigGetter
	listLoadingCfg   LoadingConfigGetter
	searchLoadingCfg LoadingConfigGetter
}

func InGroup(group *EndpointGroup) *crudOptions {
	return &crudOptions{
		epGroup: group,
	}
}

func (thisOpt *crudOptions) AllowListing() *crudOptions {
	thisOpt.withList = true
	return thisOpt
}

func (thisOpt *crudOptions) disableListing() *crudOptions {
	thisOpt.withList = false
	return thisOpt
}

func (thisOpt *crudOptions) ReadBObjsWith(loading LoadingConfigGetter) *crudOptions {
	thisOpt.readLoadingCfg = loading
	return thisOpt
}

func (thisOpt *crudOptions) ListBObjsWith(loading LoadingConfigGetter) *crudOptions {
	thisOpt.listLoadingCfg = loading
	return thisOpt
}

func (thisOpt *crudOptions) SearchBObjsWith(loading LoadingConfigGetter) *crudOptions {
	thisOpt.searchLoadingCfg = loading
	return thisOpt
}

// ------------------------------------------------------------------------------------------------
// Allowing several generic CRUD operations at once
// ------------------------------------------------------------------------------------------------

// doSetAutoCRUD sets up the generic CRUD endpoints for the given business object type (BOTYPE).
func doSetAutoCRUD[BOTYPE IBusinessObject, QUERYPARAMVALUES ISearchParamValues](opts *crudOptions) *endpointSet {
	epSet := &endpointSet{}

	epSet.add(GenericHandleCreate[BOTYPE](opts.epGroup))
	epSet.add(GenericHandleRead[BOTYPE](opts.epGroup, opts.readLoadingCfg))
	epSet.add(GenericHandleUpdate[BOTYPE](opts.epGroup))
	if opts.withList {
		epSet.add(GenericHandleList[BOTYPE, QUERYPARAMVALUES](opts.epGroup, opts.listLoadingCfg))
	}

	return epSet
}

// SetAutoCRUD sets up the generic CRUD endpoints for the given business object type (BOTYPE),
// plus a basic list endpoint with pagination parameters
func SetAutoCRUD[BOTYPE IBusinessObject](opts *crudOptions) *endpointSet {
	return doSetAutoCRUD[BOTYPE, *SearchParamValues](opts.AllowListing())
}

// SetAutoCRUDL sets up the generic CRUD endpoints for the given business object type (BOTYPE),
// plus a basic list endpoint with a specific query parameter type.
// QV represents the type of the query parameter values for the list endpoint.
func SetAutoCRUDL[BOTYPE IBusinessObject, QV ISearchParamValues](opts *crudOptions) *endpointSet {
	return doSetAutoCRUD[BOTYPE, QV](opts.AllowListing())
}

// SetAutoCRUDS sets up the generic CRUDS endpoints for the given business object type (BOTYPE)
func SetAutoCRUDS[BO IBusinessObject, QV ISearchParamValues](opts *crudOptions, searchQuery *query[BO, QV]) *endpointSet {
	epSet := doSetAutoCRUD[BO, QV](opts.disableListing())
	epSet.add(GenericHandleSearch[BO, QV](opts.epGroup, searchQuery, opts.searchLoadingCfg))
	return epSet
}

// ------------------------------------------------------------------------------------------------
// Generic CRUD operations
// ------------------------------------------------------------------------------------------------

// GenericHandleSearch creates a new endpoint for searching for instances of the given business object type (BOTYPE).
func GenericHandleSearch[BOTYPE IBusinessObject, QUERYPARAMVALUES ISearchParamValues](group *EndpointGroup,
	query IQuery, searchBObjsWith LoadingConfigGetter) *manyForOneEndpoint[QUERYPARAMVALUES, BOTYPE] {

	searchLoadingCfg := core.IfThenElse(searchBObjsWith == nil, WithFirstLayerOf[BOTYPE](), searchBObjsWith)

	ep := GetManyWithParams(
		// new (anonym) handler function here
		func(webCtx WebContext, queryParamValues QUERYPARAMVALUES) ([]BOTYPE, hstatus.Code, string) {

			// calling the Business LOgic (BLO) for business object search
			results, errSearch := SearchBusinessObjects(webCtx.GetBloContext(), query, queryParamValues, webCtx.GetResourceLoadingConfig())
			if errSearch != nil {
				return nil, hstatus.InternalServerError, fmt.Sprintf("Failed searching for '%s' instances: %s", query.getSearchedObjectsModel().GetName(), errSearch)
			}

			// found nothing?
			if len(results) == 0 {
				return nil, hstatus.NotFound, fmt.Sprintf("No '%s' instances found for the given search parameters", query.getSearchedObjectsModel().GetName())
			}

			// return the found instances
			return AllCastAndCleaned[BOTYPE](results), hstatus.OK, fmt.Sprintf("Found %d '%s' instances", len(results), query.getSearchedObjectsModel().GetName())
		},
		// passing the loading type
		searchLoadingCfg)

	ep.Label(fmt.Sprintf("Search for %s instances", ep.getResourceModel().GetName()))
	ep.Description(fmt.Sprintf("Searches for %s instances in the database using URL query parameters", ep.getResourceModel().GetName()))
	ep.InGroup(group)

	return ep
}

// GenericHandleCreate creates a new endpoint for creating new instances of the given business object type (BOTYPE).
func GenericHandleCreate[BOTYPE IBusinessObject](group *EndpointGroup) *manyForManyEndpoint[BOTYPE, BOTYPE] {
	ep := PostManyGetMany(
		// new (anonym) handler function here
		func(webCtx WebContext, inputs []BOTYPE) ([]BOTYPE, hstatus.Code, string) {
			// early return if no inputs were provided
			if len(inputs) == 0 {
				return inputs, hstatus.BadRequest, "No input provided for creating new instances"
			}

			// checking the input first
			for _, input := range inputs {
				if errValidate := input.IsModelValid(); errValidate != nil {
					return inputs, hstatus.BadRequest, fmt.Sprintf("Invalid input for creating a new '%T' instance: %s", inputs[0], errValidate)
				}
			}

			// calling the Business LOgic (BLO) for business object creation
			if errCreate := CreateBusinessObjects(webCtx.GetBloContext(), inputs...); errCreate != nil {
				return AllCleaned(inputs), hstatus.InternalServerError, fmt.Sprintf("Failed creating new '%T' instances: %s", inputs[0], errCreate)
			}

			// return the created instance after cleaning cycles
			return AllCleaned(inputs), hstatus.Created, fmt.Sprintf("Created %d new '%T' instances", len(inputs), inputs[0])
		},
		// we might be creating the business objects with their relationships
		WithFirstLayerOf[BOTYPE]())

	ep.Label(fmt.Sprintf("Create a new %s", ep.getResourceModel().GetName()))
	ep.Description(fmt.Sprintf("Performs controls and saves the given %s instance in the database", ep.getResourceModel().GetName()))
	ep.InGroup(group)

	return ep
}

// GenericHandleRead creates a new endpoint for reading one instance of the given business object type (BOTYPE).
func GenericHandleRead[BOTYPE IBusinessObject](group *EndpointGroup, readBObjWith LoadingConfigGetter) *oneForNoneEndpoint[BOTYPE] {

	boModelName := (*new(BOTYPE)).GetModelName()
	boModel := modelFor(boModelName, true)
	readLoadingCfg := core.IfThenElse(readBObjWith == nil, WithFirstLayerOf[BOTYPE](), readBObjWith)

	ep := GetOne(
		// new (anonym) handler function here
		func(webCtx WebContext) (BOTYPE, hstatus.Code, string) {
			// retrieving the ID from the URL path
			idsAsString := webCtx.GetResourceRefOrIDs()

			// checking the ID is valid
			var zero BOTYPE
			if len(idsAsString) != 1 || idsAsString[0] == "" {
				return zero, hstatus.BadRequest, fmt.Sprintf("Missing unique ID in request path for reading a '%s' instance", boModelName)
			}
			id, errConv := strconv.ParseInt(idsAsString[0], 10, 64)
			if errConv != nil {
				return zero, hstatus.BadRequest, fmt.Sprintf("Invalid ID or ref '%s' in request path for reading a '%s' instance: %s", idsAsString[0], boModelName, errConv)
			}

			// the expected output
			output := NewBusinessObject(boModelName, BObjID(id)).(BOTYPE)

			// calling the Business LOgic (BLO) for business object reading
			if errRead := ReadBusinessObjects(webCtx.GetBloContext(), webCtx.GetResourceLoadingConfig(), output); errRead != nil {
				if errors.Is(errRead, ErrBoNotFound) {
					return zero, hstatus.NotFound, fmt.Sprintf("Could not find a '%s' instance with ID '%d'", boModelName, id)
				}

				return zero, hstatus.InternalServerError, fmt.Sprintf("Failed reading '%s' instance with ID '%d': %s", boModelName, id, errRead)
			}

			return Cleaned(output), hstatus.OK, fmt.Sprintf("Read a '%s' instance with ID '%d'", boModelName, id)
		},
		// passing the loading config
		readLoadingCfg)

	ep.TargetWith(boModel.getIdField())
	ep.Label(fmt.Sprintf("Read a %s instance", ep.getResourceModel().GetName()))
	ep.Description(fmt.Sprintf("Reads a %s instance from the database using its ID", ep.getResourceModel().GetName()))
	ep.InGroup(group)

	return ep
}

// GenericHandleUpdate creates a new endpoint for updating existing instances of the given business object type (BOTYPE).
func GenericHandleUpdate[BOTYPE IBusinessObject](group *EndpointGroup) *manyForManyEndpoint[BOTYPE, BOTYPE] {
	ep := PutManyGetMany(
		// new (anonym) handler function here
		func(webCtx WebContext, inputs []BOTYPE) ([]BOTYPE, hstatus.Code, string) {
			// early return if no inputs were provided
			if len(inputs) == 0 {
				return inputs, hstatus.BadRequest, "No input provided for updating instances"
			}

			// checking the input first
			for _, input := range inputs {
				if errValidate := input.IsModelValid(); errValidate != nil {
					return inputs, hstatus.BadRequest, fmt.Sprintf("Invalid input for updating a '%T' instance: %s", input, errValidate)
				}
			}

			// calling the Business LOgic (BLO) for business object update
			if errUpdate := UpdateBusinessObjects(webCtx.GetBloContext(), inputs...); errUpdate != nil {
				return AllCleaned(inputs), hstatus.InternalServerError, fmt.Sprintf("Failed updating '%T' instances: %s", inputs[0], errUpdate)
			}

			// return the created instance
			return AllCleaned(inputs), hstatus.OK, fmt.Sprintf("Updated %d '%T' instances", len(inputs), inputs[0])
		},
		// not loading anything in this
		WithOnlyFieldsOf[BOTYPE]())

	ep.Label(fmt.Sprintf("Update existing %s instances", ep.getResourceModel().GetName()))
	ep.Description(fmt.Sprintf("Performs controls and updates the given %s instances in the database", ep.getResourceModel().GetName()))
	ep.InGroup(group)

	return ep
}

// GenericHandleList creates a new endpoint for searching for instances of the given business object type (BOTYPE).
func GenericHandleList[BOTYPE IBusinessObject, QUERYPARAMVALUES ISearchParamValues](group *EndpointGroup, listBObjWith LoadingConfigGetter) *manyForOneEndpoint[QUERYPARAMVALUES, BOTYPE] {

	listLoadingCfg := core.IfThenElse(listBObjWith == nil, WithOnlyFieldsOf[BOTYPE](), listBObjWith)
	query := Find[BOTYPE, QUERYPARAMVALUES]()

	ep := GetManyWithParams(
		// new (anonym) handler function here
		func(webCtx WebContext, queryParamValues QUERYPARAMVALUES) ([]BOTYPE, hstatus.Code, string) {

			// calling the Business LOgic (BLO) for business object search
			results, errSearch := SearchBusinessObjects(webCtx.GetBloContext(), query, queryParamValues, webCtx.GetResourceLoadingConfig())
			if errSearch != nil {
				return nil, hstatus.InternalServerError, fmt.Sprintf("Failed retrieving '%s' instances: %s", query.getSearchedObjectsModel().GetName(), errSearch)
			}

			// found nothing?
			if len(results) == 0 {
				return nil, hstatus.NotFound, fmt.Sprintf("No '%s' instances found for the given parameters", query.getSearchedObjectsModel().GetName())
			}

			// return the found instances
			return AllCastAndCleaned[BOTYPE](results), hstatus.OK, fmt.Sprintf("Found %d '%s' instances", len(results), query.getSearchedObjectsModel().GetName())
		},
		// passing the loading type
		listLoadingCfg)

	ep.Label(fmt.Sprintf("List %s instances", ep.getResourceModel().GetName()))
	ep.Description(fmt.Sprintf("Retrieves %s instances from the database", ep.getResourceModel().GetName()))
	ep.InGroup(group)

	return ep
}
