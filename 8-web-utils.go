package goald

import core "github.com/aldesgroup/corego"

// ------------------------------------------------------------------------------------------------
// Preparing the business objects for output
// ------------------------------------------------------------------------------------------------

// Cleaned is a utility function that removes cycles from a business object and returns it.
func Cleaned[BOTYPE IBusinessObject](bObj BOTYPE) BOTYPE {
	bObj.WithRemovedCycles(NewCycleVisits())
	bObj.SetModelNames()
	return bObj
}

// AllCleaned is a utility function that removes cycles from a slice of business objects and returns it.
func AllCleaned[BOTYPE IBusinessObject](bObjs []BOTYPE) []BOTYPE {
	for _, bObj := range bObjs {
		bObj.WithRemovedCycles(NewCycleVisits())
		bObj.SetModelNames()
	}
	return bObjs
}

// AllCastAndCleaned removes cycles from a slice of business objects and casts each of them to the specified type BOTYPE.
func AllCastAndCleaned[BOTYPE IBusinessObject](bObjs []IBusinessObject) []BOTYPE {
	castBObjs := make([]BOTYPE, len(bObjs))
	for i, bObj := range bObjs {
		bObj.WithRemovedCycles(NewCycleVisits())
		bObj.SetModelNames()
		castBObjs[i] = bObj.(BOTYPE)
	}
	return castBObjs
}

// ------------------------------------------------------------------------------------------------
// How the output business objects should be loaded
// ------------------------------------------------------------------------------------------------

type LoadingConfigGetter func() ILoadingConfig

func OutputLoadedWith(loadingConfig ILoadingConfig) LoadingConfigGetter {
	return func() ILoadingConfig {
		return loadingConfig
	}
}

func WithOnlyFieldsOf[BOTYPE IBusinessObject]() LoadingConfigGetter {
	return func() ILoadingConfig {
		return Load(modelFor((*new(BOTYPE)).GetModelName(), true))
	}
}

func WithFirstLayerOf[BOTYPE IBusinessObject]() LoadingConfigGetter {
	return func() ILoadingConfig {
		model := modelFor((*new(BOTYPE)).GetModelName(), true)
		firstLayer := []ILoadingConfig{}
		for _, relationship := range core.GetSortedValues(model.getRelationships()) {
			firstLayer = append(firstLayer, With(relationship))
		}
		return Load(model, firstLayer...)
	}
}
