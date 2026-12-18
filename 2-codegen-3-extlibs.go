// ------------------------------------------------------------------------------------------------
// Here is the code used to find out which TS library - e.g. goaldr for goald - provides the models
// & enums of a Go module, so that they're not generated again in the apps and libs using them.
// The names of the TS libraries come from the aldev configuration of each module, which passes them
// to the code generation; they're then registered along with the module's business objects & enums.
// ------------------------------------------------------------------------------------------------
package goald

// The TS libraries - web & native - that provide the models & enums of the module running the code generation.
// Filled from the program's arguments - which come from the aldev configuration - when running the code generation.
var codegenTSLibs tsLibs

// returns the name of the TS library providing the models & enums of the given Go module, e.g. "goaldr"
// for a web app and the "goald" module; it's "" for the current module, whose models & enums are the ones
// we generate, and for the modules that have no TS library - which models & enums we also generate then.
func tsLibProviding(module sourceModuleName, isWebapp bool) string {
	if module == "" || module == getCurrentSourceModuleName() {
		return ""
	}

	libs := getTSLibs(module)
	if isWebapp {
		return libs.web
	}

	return libs.native
}
