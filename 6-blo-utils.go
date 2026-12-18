package goald

import (
	"fmt"
	"slices"
	"strings"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// Handling slices of business objects
// ------------------------------------------------------------------------------------------------

// IsNilBO returns true if the business object is a nil interface, or an interface holding a nil pointer
// (e.g. an unset single-valued relationship), which a simple "== nil" check wouldn't catch
func IsNilBO(bObj IBusinessObject) bool {
	return bObj == nil || bObj.IsNil()
}

// AddAndGetIDs adds all the given business objects to the cache and returns a map of all their IDs grouped by model name.
func (thisCache *BObjCache) AddAndGetIDs[BOTYPE IBusinessObject](bObjs []BOTYPE) (allBObjIDs map[utils.ModelName][]any) {
	allBObjIDs = make(map[utils.ModelName][]any)

	// iterating to build the result
	for _, bObj := range bObjs {
		// caching the object
		thisCache.Set(bObj)

		// gathering its ID along with the IDs of the objects of the same model
		allBObjIDs[bObj.GetModelName()] = append(allBObjIDs[bObj.GetModelName()], bObj.GetID())
	}

	return
}

// ------------------------------------------------------------------------------------------------
// Removing cycles from business objects
// ------------------------------------------------------------------------------------------------

type visitState int

const (
	visitStateVISITING visitState = iota + 1 // the business object is on the path currently being walked
	visitStateDONE                           // the business object, and everything it leads to, has been fully walked
)

// CycleVisits keeps track of the business objects that have been, or are being, walked when removing cycles;
// objects are tracked by identity, not by model name & ID, so that unsaved objects can't collide; it also
// holds the stubs used to cut the cycles; being made of maps only, it is passed around by pointer, like the other caches
type CycleVisits struct {
	states map[IBusinessObject]visitState
	stubs  map[boKey]IBusinessObject
}

func NewCycleVisits() *CycleVisits {
	return &CycleVisits{
		states: map[IBusinessObject]visitState{},
		stubs:  map[boKey]IBusinessObject{},
	}
}

// IsVisiting returns whether the given business object is on the path currently being walked, i.e. whether reaching it again closes a cycle
func (thisVisits *CycleVisits) IsVisiting(bObj IBusinessObject) bool {
	return thisVisits.states[bObj] == visitStateVISITING
}

// IsDone returns whether the given business object has already been fully walked
func (thisVisits *CycleVisits) IsDone(bObj IBusinessObject) bool {
	return thisVisits.states[bObj] == visitStateDONE
}

// StartVisiting marks the given business object as being on the path currently being walked
func (thisVisits *CycleVisits) StartVisiting(bObj IBusinessObject) {
	thisVisits.states[bObj] = visitStateVISITING
}

// EndVisiting marks the given business object as fully walked
func (thisVisits *CycleVisits) EndVisiting(bObj IBusinessObject) {
	thisVisits.states[bObj] = visitStateDONE
}

// StubFor returns a bare business object (model name & ID only) standing for the given one, to cut a cycle with;
// a saved business object always gets the same stub, which is created and cached the first time it's needed,
// whereas an unsaved one - which can't be identified by its ID - always gets a new stub
func (thisVisits *CycleVisits) StubFor(bObj IBusinessObject) IBusinessObject {
	if bObj.GetID() == 0 {
		return NewBusinessObject(bObj.GetModelName(), 0)
	}

	key := boKey{id: bObj.GetID(), mdl: bObj.GetModelName()}
	if stub, exists := thisVisits.stubs[key]; exists {
		return stub
	}

	stub := NewBusinessObject(key.mdl, key.id)
	thisVisits.stubs[key] = stub

	return stub
}

// ------------------------------------------------------------------------------------------------
// Duplication of business objects
// ------------------------------------------------------------------------------------------------

type DuplicationMode string

const (
	DuplicationModeBARE                    DuplicationMode = "bare"
	DuplicationModeONLYxFIELDS             DuplicationMode = "only_fields"
	DuplicationModeKEEPxSAMExRELATIONSHIPS DuplicationMode = "keep_same_relationships"
	DuplicationModeDUPLICATExRELATIONSHIPS DuplicationMode = "duplicate_relationships"
)

// GetDuplicationCache returns a duplication cache if the mode requires duplicating relationships, otherwise it returns nil.
func GetDuplicationCache(mode DuplicationMode, optCache ...*BObjCache) *BObjCache {
	// only create a duplication cache if we're duplicating relationships
	if mode != DuplicationModeDUPLICATExRELATIONSHIPS {
		return nil
	}

	if len(optCache) > 0 {
		return optCache[0]
	}

	return NewBObjCache()
}

// Makes a new slice with clones of the given business objects, and retrieves how they've being loaded
func duplicateBOsWithLoading[BOTYPE IBusinessObject](model IBusinessObjectModel, bObjs []BOTYPE) (clones []BOTYPE, loadingConf ILoadingConfig, err Error) {
	// nothing to do here
	if len(bObjs) == 0 {
		return nil, nil, nil
	}

	// getting one BO as a reference to retrieve how it has been loaded, so we can load the clones the same way
	ref := bObjs[0]
	withRelationships := []ILoadingConfig{}
	for _, loaded := range ref.getLoaded() {
		withRelationships = append(withRelationships, With(model.getRelationship(string(loaded))))
	}
	loadingConf = Load(model, withRelationships...)

	// checking all the given BOs have been loaded the same way, and clones for each of them
	clones = make([]BOTYPE, len(bObjs))
	for i, bObj := range bObjs {
		// not cloning a BO without an ID
		if bObj.GetID() <= 0 {
			return nil, nil, FuncError("cannot clone a business object without an ID (the one at index %d)", i)
		}

		// retrieving how the original BO has been loaded, so we can load the clone the same way
		if i > 0 && !bObj.getLoaded().equals(ref.getLoaded()) {
			return nil, nil, FuncError("the given business objects are not loaded the same way: %+v (0) vs %+v (%d)", ref.getLoaded(), bObj.getLoaded(), i)
		}

		// adding an empty BO of the same model with the same ID
		clones[i] = bObj.Duplicate(DuplicationModeBARE, true).(BOTYPE)
	}

	return
}

func DuplicateSlice[BOTYPE IBusinessObject](bObjs []BOTYPE, mode DuplicationMode, keepIDs bool, cache *BObjCache) (clones []BOTYPE) {
	clones = make([]BOTYPE, len(bObjs))
	for i, bObj := range bObjs {
		clones[i] = bObj.Duplicate(mode, keepIDs, cache).(BOTYPE)
	}
	return clones
}

// // getUniqueKeyColumns checks that the given properties are a unique key of the given model - either a single UNIQUE field, or
// // a declared unique combination of properties - and returns the corresponding comma-separated column list
// func getUniqueKeyColumns(model IBusinessObjectModel, uniqueKey []IBusinessObjectProperty) (string, goald.Error) {
// 	if len(uniqueKey) == 0 {
// 		return "", fmt.Errorf("no unique key given")
// 	}

// 	names := make([]string, len(uniqueKey))
// 	columns := make([]string, len(uniqueKey))
// 	for i, prop := range uniqueKey {
// 		names[i] = prop.GetName()
// 		columns[i] = prop.getColumnName()
// 	}

// 	// UNIQUE constraints are only created for single fields so far, not for relationships
// 	if len(uniqueKey) == 1 {
// 		if _, isRelationship := uniqueKey[0].(*Relationship); !isRelationship && uniqueKey[0].isUnique() {
// 			return columns[0], nil
// 		}
// 	}

// 	// else the given properties must match one of the unique combinations, in any order
// 	for _, combination := range model.getUniqueCombinations() {
// 		if len(combination) == len(uniqueKey) && !slices.ContainsFunc(combination, func(prop IBusinessObjectProperty) bool {
// 			return !slices.Contains(names, prop.GetName())
// 		}) {
// 			return strings.Join(columns, ", "), nil
// 		}
// 	}

// 	return "", fmt.Errorf("(%s) is not a unique key of '%s'", strings.Join(names, ", "), model.GetName())
// }

// ------------------------------------------------------------------------------------------------
// Loading configs
// ------------------------------------------------------------------------------------------------

type ILoadingConfig interface {
	withParent(parent ILoadingConfig) ILoadingConfig
	getRelationshipsToLoad() []ILoadingConfig
	getLoadedRelationships() loadedRelationships
	getCurrentRelationship() *Relationship
	getRelationshipsOwner() IBusinessObjectModel // the model whose relationships are loaded by this config
	ToString(indent ...int) string
}

type loadingConfig struct {
	parent              ILoadingConfig
	relationshipsOwner  IBusinessObjectModel
	currentRelationship *Relationship
	relationshipsToLoad []ILoadingConfig
	relationshipsNames  loadedRelationships
}

func (cfg *loadingConfig) getRelationshipsOwner() IBusinessObjectModel {
	return cfg.relationshipsOwner
}

// returns a copy of this config attached to the given parent, so that a config can be safely shared and reused
// (e.g. kept in a package variable) without being mutated by the configs nesting it
func (cfg *loadingConfig) withParent(parent ILoadingConfig) ILoadingConfig {
	attached := *cfg
	attached.parent = parent
	return &attached
}

// adds sub-configs to this one; a root config (i.e. a Load, that is not about a relationship) has nothing to attach
// by itself, so what it loads is loaded from this config's models instead
func (cfg *loadingConfig) addSubConfigs(with []ILoadingConfig) {
	for _, subConfig := range with {
		if subConfig.getCurrentRelationship() == nil {
			cfg.addSubConfigs(subConfig.getRelationshipsToLoad())
			continue
		}
		cfg.relationshipsToLoad = append(cfg.relationshipsToLoad, subConfig.withParent(cfg))
		cfg.relationshipsNames = append(cfg.relationshipsNames, loadedRelationship(subConfig.getCurrentRelationship().GetName()))
	}
	slices.Sort(cfg.relationshipsNames)
}

func (cfg *loadingConfig) getRelationshipsToLoad() []ILoadingConfig {
	return cfg.relationshipsToLoad
}

func (cfg *loadingConfig) getLoadedRelationships() loadedRelationships {
	return cfg.relationshipsNames
}

func (cfg *loadingConfig) getCurrentRelationship() *Relationship {
	return cfg.currentRelationship
}

func (cfg *loadingConfig) ToString(indent ...int) string {
	ind := 0
	if len(indent) > 0 {
		ind = indent[0]
	}
	prefix := strings.Repeat("  ", ind)

	result := ""

	if cfg.parent == nil {
		result = prefix + fmt.Sprintf("loading '%s' with:", cfg.relationshipsOwner.GetName())
	} else if ind == 0 {
		result = prefix + fmt.Sprintf("loading '%s' (from '%s#%s')%s",
			strings.Join(core.ToStrings(cfg.currentRelationship.getTargetModelNames()), ", "),
			cfg.relationshipsOwner.GetName(),
			cfg.currentRelationship.name,
			core.IfThenElse(len(cfg.relationshipsToLoad) > 0, " with:", "."),
		)
	}

	for _, subConfig := range cfg.relationshipsToLoad {
		result += "\n" + prefix + fmt.Sprintf("  - %s (%v)", subConfig.getCurrentRelationship().name, subConfig.getCurrentRelationship().getTargetModelNames())
		result += subConfig.ToString(ind + 1)
	}

	return result
}

func Load(model IBusinessObjectModel, with ...ILoadingConfig) ILoadingConfig {
	thisConfig := &loadingConfig{
		relationshipsOwner: model,
	}
	thisConfig.addSubConfigs(with)
	return thisConfig
}

func With(relationship *Relationship, with ...ILoadingConfig) ILoadingConfig {
	thisConfig := &loadingConfig{
		relationshipsOwner:  relationship.owner,
		currentRelationship: relationship,
	}
	thisConfig.addSubConfigs(with)
	return thisConfig
}

// getLoadedModels extracts all the business object models involved in the given loading config
func getLoadedModels(cfg ILoadingConfig) map[utils.ModelName]IBusinessObjectModel {
	models := map[utils.ModelName]IBusinessObjectModel{}

	if cfg == nil {
		return models
	}

	if cfg.getCurrentRelationship() != nil {
		for _, model := range cfg.getCurrentRelationship().getTargetModels() {
			models[model.GetName()] = model
		}
	}
	for _, subConfig := range cfg.getRelationshipsToLoad() {
		for name, model := range getLoadedModels(subConfig) {
			models[name] = model
		}
	}

	return models
}

// ------------------------------------------------------------------------------------------------
// Keeping track of the loaded relationships for a business object
// ------------------------------------------------------------------------------------------------

type loadedRelationship string
type loadedRelationships []loadedRelationship

func (loaded loadedRelationships) equals(other loadedRelationships) bool {
	if len(loaded) != len(other) {
		return false
	}
	for i, rel := range loaded {
		if rel != other[i] {
			return false
		}
	}
	return true
}

func (loaded loadedRelationships) has(rel *Relationship) bool {
	for _, r := range loaded {
		if r == loadedRelationship(rel.GetName()) {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------------------------------------------
// Utils
// ------------------------------------------------------------------------------------------------

func logObjs(bloCtx BloContext, bObjs []IBusinessObject, reasonForLogging string, args ...any) {
	if bloCtx.IsTraceEnabled() {
		objStrings := fmt.Sprintf("[%s]", strings.Join(core.MapFn(bObjs, func(bObj IBusinessObject) string {
			return fmt.Sprintf("%s (%p)", KeyFor(bObj), bObj)
		}), ", "))
		bloCtx.Trace("----------------------------------------------")
		bloCtx.Trace(fmt.Sprintf(reasonForLogging+": "+objStrings, args...))
		bloCtx.Trace("----------------------------------------------")
	}
}

func logIDs(bloCtx BloContext, bObjIDs []any, reasonForLogging string, args ...any) {
	if bloCtx.IsTraceEnabled() {
		objStrings := fmt.Sprintf("[%s]", strings.Join(core.MapFn(bObjIDs, func(id any) string {
			return fmt.Sprintf("%d", id)
		}), ", "))
		bloCtx.Trace("----------------------------------------------")
		bloCtx.Trace(fmt.Sprintf(reasonForLogging+": "+objStrings, args...))
		bloCtx.Trace("----------------------------------------------")
	}
}
