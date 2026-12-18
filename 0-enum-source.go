package goald

import (
	"fmt"
	"reflect"

	core "github.com/aldesgroup/corego"
)

// ------------------------------------------------------------------------------------------------
// Generic definition for the enum sources
// ------------------------------------------------------------------------------------------------

// An Enum Source is an object associated with a specific enum type. Enums are a kind of singleton business objects,
// with a few instances per type, and no persistence. Enum Sources are responsible for mainly these things:
// - knowing which module and package an enum type is from
// - knowing the last modification date of the file declaring an enum type
// - instantiating an enum value, from which we can get all the values & labels of the enum type
type IEnumSource interface {
	ISource

	// technical properties
	GetName() string // the name of the enum type, e.g. SystemType

	// public methods
	NewEnumValue() IEnum // a function to instantiate 1 value (the zero one) of the enum type corresponding to this entry
}

// An internal struct that should implement IEnumSource
type baseEnumSource struct {
	baseSource
	enumName string
	goFile   string // when generating code: the name of the Go file declaring the enum
}

func NewEnumSource(srcPath string, enumName string, lastModification string) IEnumSource {
	return &baseEnumSource{
		lastMod: parseLastModification(lastModification), srcPath: srcPath,
		enumName: enumName,
	}
}

func (this *baseEnumSource) GetName() string {
	return this.enumName
}

// NewEnumValue implements [IEnumSource].
func (this *baseEnumSource) NewEnumValue() IEnum {
	panic("unimplemented")
}

// ------------------------------------------------------------------------------------------------
// Utils
// ------------------------------------------------------------------------------------------------

// returns the name of the Go type of an enum field
func enumNameOfField(model IBusinessObjectModel, field IField) string {
	structField, found := reflect.TypeOf(model.NewObject()).Elem().FieldByName(field.GetName())
	core.PanicMsgIf(!found, "Could not find field '%s' in the Go type of model '%s'", field.GetName(), model.GetName())

	return structField.Type.Name()
}

// returns the enum source registered for the given enum type name, or nil
func getEnumSource(enumTypeName string) IEnumSource {
	enumRegistry.mx.Lock()
	defer enumRegistry.mx.Unlock()

	return enumRegistry.items[enumTypeName]
}

// returns the enum source registered for the given enum type name, panicking with a useful message if there's none
func mustGetEnumSource(enumTypeName string, usedBy string) IEnumSource {
	source := getEnumSource(enumTypeName)
	core.PanicMsgIf(source == nil, "Enum type '%s', used by %s, is not registered. Enums must be declared in a file where the type "+
		"has a value-receiver Val(), String() and Values() methods, and be registered by running the code generation "+
		"(step 1), which adds a RegisterEnum(...) line in the registry file of the enum's package.", enumTypeName, usedBy)

	return source
}

func enumUsedBy(model IBusinessObjectModel, field IField) string {
	return fmt.Sprintf("field '%s' of model '%s'", field.GetName(), model.GetName())
}
