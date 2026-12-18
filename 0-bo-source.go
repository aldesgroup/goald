package goald

import (
	"path"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// What all the sources have in common: business object model sources & enum sources
// ------------------------------------------------------------------------------------------------

// A source is a static piece of information about something that's declared in the code - a business object
// model, an enum - and that we need to know about at runtime and when generating code. A source knows:
// - which module and package the thing is from
// - the last modification date of the file declaring it
type ISource interface {
	getLastMod() time.Time             // last modification of the associated declaration
	getModule() sourceModuleName       // the application or library in which the associated thing is developed
	setModule(module sourceModuleName) // setting the module
	getSrcPath() string                // source path of the associated thing
	getSrcPathName() string            // the name of the package the associated thing is from
	isFromDir(dirName string) bool     // tells if the associated thing is from the given package
	isInGoald() bool                   // tells if the associated thing is part of the Goald framework
}

// An internal struct that implements ISource
type baseSource struct {
	lastMod time.Time
	module  sourceModuleName
	srcPath string
}

func (this *baseSource) getLastMod() time.Time {
	return this.lastMod
}

func (this *baseSource) setModule(module sourceModuleName) {
	this.module = module
}

func (this *baseSource) getModule() sourceModuleName {
	return this.module
}

func (this *baseSource) getSrcPath() string {
	return this.srcPath
}

func (this *baseSource) getSrcPathName() string {
	return path.Base(this.srcPath)
}

func (this *baseSource) isFromDir(dirName string) bool {
	return (this.getModule() == getCurrentSourceModuleName() && this.getSrcPathName() == dirName)
}

func (this *baseSource) isInGoald() bool {
	return this.getSrcPath() == "." && (getCurrentSourceModuleName() == "goald" || this.getModule() == "goald")
}

func parseLastModification(lastModification string) time.Time {
	date, errParse := time.Parse(time.RFC3339, lastModification)
	core.PanicMsgIfErr(errParse, "'%s' has an invalid date format (which is: 2006-01-02 15:04:05)", lastModification)

	return date
}

// ------------------------------------------------------------------------------------------------
// Generic definition for the business object model sources
// ------------------------------------------------------------------------------------------------

// A Business Object Model Source is an object associated with a specific Business Object Model.
// Business Object Model Sources are responsible for mainly these things:
// - knowing which module and package a business object is from
// - knowing the last modification date of a business object model
// - instantiating new business objects of a given model
type IBusinessObjectModelSource interface {
	ISource

	// technical properties
	GetName() utils.ModelName // the name of the model
	isInterface() bool        // tells if the model is a concrete one, or an interface

	// public methods
	AsInterface() IBusinessObjectModelSource  // sets the model as an interface
	NewObject() any                           // a function to instantiate 1 BO corresponding to this entry
	NewSlice() any                            // a function to instantiate an empty slice (pointer) of BOs corresponding to this entry
	AppendToSlice(slicePtr any, bObj any) any // appends a BO (from NewObject) onto a slice (from NewSlice), returning the slice pointer
}

// ------------------------------------------------------------------------------------------------
// Base implementation and constructor using it
// ------------------------------------------------------------------------------------------------

// An internal struct that should implement IBusinessObjectModelSource
type baseBusinessObjectModelSource struct {
	baseSource
	modelName utils.ModelName
	intrface  bool
	imports   []string // only filled when parsing the code: the packages imported by the file declaring the business object
}

func NewBusinessObjectModelSource(srcPath string, modelName utils.ModelName, lastModification string) IBusinessObjectModelSource {
	return &baseBusinessObjectModelSource{
		lastMod:   parseLastModification(lastModification),
		srcPath:   srcPath,
		modelName: modelName,
	}
}

// ------------------------------------------------------------------------------------------------
// Private methods
// ------------------------------------------------------------------------------------------------

func (this *baseBusinessObjectModelSource) GetName() utils.ModelName {
	return this.modelName
}

func (this *baseBusinessObjectModelSource) isInterface() bool {
	return this.intrface
}

// ------------------------------------------------------------------------------------------------
// Public methods
// ------------------------------------------------------------------------------------------------

func (this *baseBusinessObjectModelSource) AsInterface() IBusinessObjectModelSource {
	this.intrface = true
	return this
}

// NewObject implements [IBusinessObjectModelSource].
func (this *baseBusinessObjectModelSource) NewObject() any {
	panic("unimplemented")
}

// NewSlice implements [IBusinessObjectModelSource].
func (this *baseBusinessObjectModelSource) NewSlice() any {
	panic("unimplemented")
}

// AppendToSlice implements [IBusinessObjectModelSource].
func (this *baseBusinessObjectModelSource) AppendToSlice(slicePtr any, bObj any) any {
	panic("unimplemented")
}

// ------------------------------------------------------------------------------------------------
// Utils helping with code modules
// ------------------------------------------------------------------------------------------------

type sourceModuleName string

var (
	currentSourceModule     string
	currentSourceModuleName sourceModuleName
)

// returns this module's path, e.g. "github.com/aldesgroup/goald/v2"
func getCurrentSourceModule() string {
	if currentSourceModule == "" {
		bi, ok := debug.ReadBuildInfo()
		if !ok {
			core.PanicMsg("Could not read the build infos!")
		}

		currentSourceModule = bi.Main.Path
	}

	return currentSourceModule
}

// returns this module's name, e.g. "goald"
func getCurrentSourceModuleName() sourceModuleName {
	if currentSourceModuleName == "" {
		currentSourceModuleName = sourceModuleName(path.Base(getCurrentSourceModule()))
		if ver := string(currentSourceModuleName); strings.HasPrefix(ver, "v") && len(ver) > 1 {
			if _, err := strconv.Atoi(ver[1:]); err == nil {
				currentSourceModuleName = sourceModuleName(path.Base(core.Before(getCurrentSourceModule(), "/"+ver)))
			}
		}
		core.Println("getCurrentSourceModule() : %s", getCurrentSourceModule())
		core.Println("currentSourceModuleName : %s", currentSourceModuleName)
	}

	return currentSourceModuleName
}

// ------------------------------------------------------------------------------------------------
// Proxying the source methods to the model
// ------------------------------------------------------------------------------------------------

func (boModel *businessObjectModel) getLastMod() time.Time {
	return boModel.source.getLastMod()
}
func (boModel *businessObjectModel) getModule() sourceModuleName {
	return boModel.source.getModule()
}
func (boModel *businessObjectModel) setModule(module sourceModuleName) {
	boModel.source.setModule(module)
}
func (boModel *businessObjectModel) getSrcPath() string {
	return boModel.source.getSrcPath()
}
func (boModel *businessObjectModel) getSrcPathName() string {
	return boModel.source.getSrcPathName()
}
func (boModel *businessObjectModel) isInterface() bool {
	return boModel.source.isInterface()
}
func (boModel *businessObjectModel) isFromDir(dirName string) bool {
	return boModel.source.isFromDir(dirName)
}
func (boModel *businessObjectModel) isInGoald() bool {
	return boModel.source.isInGoald()
}
func (boModel *businessObjectModel) AsInterface() IBusinessObjectModelSource {
	return boModel.source.AsInterface()
}
func (boModel *businessObjectModel) NewObject() any {
	return boModel.source.NewObject()
}
func (boModel *businessObjectModel) NewSlice() any {
	return boModel.source.NewSlice()
}
func (boModel *businessObjectModel) AppendToSlice(slicePtr any, bObj any) any {
	return boModel.source.AppendToSlice(slicePtr, bObj)
}
