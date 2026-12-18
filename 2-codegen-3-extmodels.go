// ------------------------------------------------------------------------------------------------
// Here is the code used for generating the BO models in the web app
// ------------------------------------------------------------------------------------------------
package goald

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/logging"
	"github.com/aldesgroup/goald/v2/features/reflection"
)

// ------------------------------------------------------------------------------------------------
// constants, variables, useful structs... & main generation function
// ------------------------------------------------------------------------------------------------

var (
	modelsDIRNAME = "models"
	modelsDIRPATH = path.Join("src", "components", modelsDIRNAME)
	handledModels = map[IBusinessObjectModel]bool{}
)

const (
	newFieldNAME = "newField"
	newModelNAME = "newModel"
)

// TODO maybe do not collocate everything on the server... let's change the receiver here

func (thisServer *server) generateAllExternalModels(destdir string, regen bool, isWebapp bool) {
	// if the destination does not exist, we don't do anything
	if !core.DirExists(destdir) {
		return
	}

	// the enum files to generate
	generatedEnums := map[string]IEnumSource{}

	// the names of the models handled here, i.e. those not provided by a vendored TS library
	generatedModels := map[string]IBusinessObjectModel{}

	// scanning for BOs involved in endpoints used from the web app
	for _, ep := range restRegistry.endpoints {
		if (isWebapp && ep.isCalledFromWebApp()) || (!isWebapp && ep.isCalledFromNativeApp()) {

			// generating the model for the endpoint resource
			thisServer.generateExternalModel(destdir, ep.getResourceModel(), generatedEnums, generatedModels, regen, isWebapp)
			thisServer.generateExternalModels(destdir, ep.getResourceModel(), generatedEnums, generatedModels, regen, isWebapp)

			// if the endpoint admits a BO as an input (body or URL params), then we also need the model in the webapp
			if ep.getInputOrParamsModel() != nil {
				thisServer.generateExternalModel(destdir, ep.getInputOrParamsModel(), generatedEnums, generatedModels, regen, isWebapp)
				thisServer.generateExternalModels(destdir, ep.getInputOrParamsModel(), generatedEnums, generatedModels, regen, isWebapp)
			}

			// now we go deeper down the layers if so required by the loading config
			for _, model := range getLoadedModels(ep.getLoadingConfig()) {
				thisServer.generateExternalModel(destdir, model, generatedEnums, generatedModels, regen, isWebapp)
			}
		}
	}

	// enum files generation
	for enumType, enumSource := range generatedEnums {
		thisServer.generateWebAppEnum(destdir, enumType, enumSource, regen)
	}

	// the file exposing all of what's been handled here
	thisServer.generateModelsBarrel(destdir, core.GetSortedKeys(generatedModels), core.GetSortedKeys(generatedEnums))
}

// the name of the TS type of the data of a model; it can't be the model's name, as this is also the name of the
// relationships pointing to it - e.g. "User" in a model pointing to the user model - and a file declares both
func tsDataTypeName(boModel IBusinessObjectModel) string {
	return string(boModel.GetName()) + "AsType"
}

// where the generated TS files go
func tsModelsDir(destdir string) string {
	// if the destination directory is outside the current project, we take it as is
	if strings.HasPrefix(destdir, "..") {
		return path.Join(destdir, modelsDIRNAME)
	}

	return path.Join(destdir, modelsDIRPATH)
}

// the URL of the endpoints dealing with a model's resources; the base path of an endpoint is the lower-cased name
// of its resource model, which is more reliable than looking for an endpoint using the model in some way
func tsModelURL(boModel IBusinessObjectModel) string {
	return apiPath + "/" + strings.ToLower(string(boModel.GetName()))
}

type codeContext struct {
	enumLibs    map[string]string      // for the enums provided by a TS library: the name of this library
	enumSources map[string]IEnumSource // all the enums used by the business object, whoever provides them
	bObjType    reflection.GoaldType
}

func (ctx *codeContext) getEnumType(field IField) string {
	return ctx.bObjType.FieldByName(field.GetName()).Type().Name()
}

func (ctx *codeContext) getFirstEnumValue(enumType string) string {
	return core.GetFirstMapValue(ctx.enumSources[enumType].NewEnumValue().Values())
}

func (thisServer *server) generateExternalModel(destdir string, boModel IBusinessObjectModel, generatedEnums map[string]IEnumSource,
	generatedModels map[string]IBusinessObjectModel, regen bool, isWebapp bool) {

	// already done this?
	if handledModels[boModel] {
		return
	}

	// but we're doing this now
	handledModels[boModel] = true

	// the file we're dealing with
	modelName := core.PascalToCamel(string(boModel.GetName()))
	filepath := path.Join(tsModelsDir(destdir), modelName+".ts")

	// is this model provided by a TS library already vendored here? If so, it must be used from there, not generated again
	if lib := tsLibProviding(boModel.getModule(), isWebapp); lib != "" {
		if core.FileExists(filepath) {
			thisServer.Warn(fmt.Sprintf("File %s duplicates the model %s provided by %s: it can be deleted", filepath, boModel.GetName(), lib))
		}
		return
	}

	// this one is ours
	generatedModels[modelName] = boModel

	// the business object we're dealing with
	boFields := core.GetSortedValues(boModel.getFields())

	// gathering needed info into a context
	codeCtx := &codeContext{
		enumLibs:    map[string]string{},
		enumSources: map[string]IEnumSource{},
		bObjType:    reflection.TypeOf(boModel.NewObject(), true),
	}

	// gathering the needed enums, except those provided by a TS library, which is the case for the ones registered
	// by another module than ours - if this module has a TS library; the enums must all be registered
	for _, field := range boFields {
		if field.getPropertyType() == propertyTypeENUM {
			enumType := codeCtx.getEnumType(field)
			enumSource := mustGetEnumSource(enumType, enumUsedBy(boModel, field))
			codeCtx.enumSources[enumType] = enumSource
			if lib := tsLibProviding(enumSource.getModule(), isWebapp); lib != "" {
				codeCtx.enumLibs[enumType] = lib
			} else {
				generatedEnums[enumType] = enumSource
			}
		}
	}

	// do we need to (re)generate the file?
	if !regen && core.FileExists(filepath) && core.EnsureModTime(filepath).After(boModel.getLastMod()) {
		return // the file already exists and is older than our changes in the BO Model file
	}

	// getting the file content - which might be empty if the file does not exist yet
	code := thisServer.parseCode(filepath).initFixedBlocks(modelName, tsModelURL(boModel), isWebapp)

	// browsing the entity's properties to fill the get / set cases in the 2 switch
	for _, field := range boFields {
		code.addFieldIfNeeded(codeCtx, modelName, field)
	}

	// adding the relationships that are loaded by the endpoints; only the ones with a unique target - that is,
	// monomorphic ones, or polymorphic ones with a single implementation here - are handled for now
	for _, relName := range core.GetSortedKeys(boModel.getRelationships()) {
		rel := boModel.getRelationship(relName)
		targetNames := rel.getTargetModelNames()
		switch {
		case len(targetNames) != 1:
			thisServer.Warn(fmt.Sprintf("Not generating relationship %s.%s, as it has %d targets %v instead of 1",
				boModel.GetName(), relName, len(targetNames), targetNames))
		case targetNames[0] == boModel.GetName():
			thisServer.Warn(fmt.Sprintf("Not generating relationship %s.%s, as it points to its own model", boModel.GetName(), relName))
		default:
			target := modelFor(targetNames[0], true)
			code.addRelationshipIfNeeded(modelName, rel, target, tsLibProviding(target.getModule(), isWebapp))
		}
	}

	// the type of the data of this model, as the backend returns it
	code.addModelTypeIfNeeded(modelName, tsDataTypeName(boModel))

	// "unpacking" the code blocks to code lines
	codeLines := []string{}
	for _, block := range code.blocks {
		// the block should at least have a non-nil code line
		if block.lines[0] != nil {
			for _, line := range block.lines {
				if line != nil {
					codeLines = append(codeLines, line.rawline)
				}
			}
		}
	}

	// writing out the code lines
	core.WriteToFile(strings.Join(codeLines, newline)+newline, filepath)
	thisServer.Info(fmt.Sprintf("(Re-)generated file %s", filepath))
}

// deals with the models targeted by the relationships of a given business object model
func (thisServer *server) generateExternalModels(destdir string, boModel IBusinessObjectModel, generatedEnums map[string]IEnumSource,
	generatedModels map[string]IBusinessObjectModel, regen bool, isWebapp bool) {

	for _, relationship := range core.GetSortedValues(boModel.getRelationships()) {
		for _, targetModel := range relationship.getTargetModels() {
			thisServer.generateExternalModel(destdir, targetModel, generatedEnums, generatedModels, regen, isWebapp)
		}
	}
}

// ------------------------------------------------------------------------------------------------
// code editing
// ------------------------------------------------------------------------------------------------

// initiating the code, with its structure, i.e. with its required imports, and the fixed variables / functions
func (thisCode *codeFile) initFixedBlocks(modelName string, modelURL string, isWebapp bool) *codeFile {
	if len(thisCode.blocks) == 0 {
		if isWebapp {
			thisCode.addNewBlock("import { newField, newModel } from '~/vendor/goaldr';", true, "", false)
		} else {
			thisCode.addNewBlock("import { newField, newModel } from '~/vendor/goaldn';", true, "", false)
		}
		thisCode.addNewBlock("export const "+modelName+" = "+newModelNAME+"('"+modelURL+"', {", true, modelName, true).appendLine("});", true)
	}

	return thisCode
}

// handling a field, adding it if not in the code already, flagging an enum for generation if it's an enum field
func (thisCode *codeFile) addFieldIfNeeded(codeCtx *codeContext, modelName string, field IField) {
	// adding to the context, and the Model file content
	if typeFamily := field.getPropertyType(); typeFamily != propertyTypeUNKNOWN && typeFamily != propertyTypeRELATIONSHIPxMONOM {
		// not handling multiple properties for now - nor the ID field
		if !field.IsMultiple() && field.GetName() != BoFieldID {
			var (
				enumType, enumVar, initVal, fieldAtomType string
			)

			// dealing with some field specificities
			switch typeFamily {
			// --- enums -------------------------------------------------------------------
			case propertyTypeENUM:
				// flagging this enum type for code generation
				enumType = codeCtx.getEnumType(field)

				// importing the enum if needed, from the TS library providing it, or from the file we generate for it
				enumVar = "_" + core.PascalToCamel(enumType)
				if enumLib := codeCtx.enumLibs[enumType]; enumLib != "" {
					thisCode.addEnumImportFromLib(enumVar, enumLib)
				} else if thisCode.blocksMap[enumVar] == nil {
					// panic(fmt.Sprintf("Missing import for '%s'; should add it after block %d", enumType, thisCode.findLastImportPosition()))
					thisCode.addEnumImport(enumVar)
				}

				// setting the field atom's type
				fieldAtomType = fmt.Sprintf("<%s.%s>", enumVar, enumType)

				// proposing an init value
				initVal = fmt.Sprintf("%s.%s", enumVar, makeEnumName(codeCtx.getFirstEnumValue(enumType)))

			// --- strings ------------------------------------------------------------------
			case propertyTypeSTRING:
				// proposing an init value
				initVal = "''"

			// --- numbers -----------------------------------------------------------------
			case propertyTypeINT, propertyTypeBIGINT, propertyTypeREAL, propertyTypeDOUBLE:
				// proposing an init value
				initVal = "0"

			// --- booleans ----------------------------------------------------------------
			case propertyTypeBOOL:
				// proposing an init value
				initVal = "false"

			// --- dates ----------------------------------------------------------------
			case propertyTypeDATE:
				// setting the field atom's type
				fieldAtomType = "<Date | null>"

				// proposing an init value
				initVal = "null"

				// SWITCH END
			}

			// adding the field name to the model block if needed
			thisCode.addMemberToModelBlock(modelName, field.GetName())

			// adding the field if needed
			missingField := thisCode.blocksMap[field.GetName()] == nil
			if missingField {
				fieldDecl := fmt.Sprintf("const %s = "+newFieldNAME+"%s('%s', {", field.GetName(), fieldAtomType, field.GetName())
				newBlock := thisCode.addNewBlockBeforeBlock(fieldDecl, true, field.GetName(), true, modelName)
				newBlock.appendLine(fmt.Sprintf("    initialValue: %s, // TODO check this proposed initial value", initVal), true)
				newBlock.appendLine("});", true)
			}

			// linking the enum's options to the field, if needed
			if typeFamily == propertyTypeENUM {
				if missingField || !thisCode.blockHasLineStartingWith(field.GetName(), "options:") {
					thisCode.insertLineIntoBlockBeforePrefix(field.GetName(), fmt.Sprintf("    options: %s.Options,", enumVar), "}")
				}

				if enumField := field.(*EnumField); len(enumField.onlyValues) > 0 {
					restrictedValues := []string{}
					for _, restrictedValue := range enumField.onlyValues {
						restrictedValues = append(restrictedValues, fmt.Sprintf("%s.%s", enumVar, makeEnumName(restrictedValue.String())))
					}
					thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    optionsOnly: [%s],", strings.Join(restrictedValues, ", ")), "optionsOnly:", "}")
				}
			}

			// handling the constraints - for numeric fields
			if numField, ok := field.(iNumericField); ok {
				// min constraint
				if numField.isMinSet() {
					switch nf := numField.(type) {
					case *IntField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    min: %d,", nf.min), "min:", "}")
					case *BigIntField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    min: %d,", nf.min), "min:", "}")
					case *RealField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    min: %f,", nf.min), "min:", "}")
					case *DoubleField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    min: %f,", nf.min), "min:", "}")
					}
				}

				// max constraint
				if numField.isMaxSet() {
					switch nf := numField.(type) {
					case *IntField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    max: %d,", nf.max), "max:", "}")
					case *BigIntField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    max: %d,", nf.max), "max:", "}")
					case *RealField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    max: %f,", nf.max), "max:", "}")
					case *DoubleField:
						thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    max: %f,", nf.max), "max:", "}")
					}
				}
			}

			// handling the constraints - for string fields
			if sf, ok := field.(*StringField); ok {
				if sf.size > 0 {
					thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    max: %d,", sf.size), "max:", "}")
				}
				if sf.atLeast > 0 {
					thisCode.updateLineIntoBlockWithPrefix(field.GetName(), fmt.Sprintf("    min: %d,", sf.atLeast), "min:", "}")
				}
			}

			// handling the constraints - misc
			if field.isMandatoryInput() {
				thisCode.updateLineIntoBlockWithPrefix(field.GetName(), "    mandatory: true,", "mandatory:", "}")
			} else {
				thisCode.updateLineIntoBlockWithPrefix(field.GetName(), "    mandatory: false,", "mandatory: true", "")
			}
		}
	}
}

// adding a field or relationship name to the model block if needed
// (the model block's ID is the model's name; members can be listed in shorthand - "Name," - or not - "Name: ...")
func (thisCode *codeFile) addMemberToModelBlock(modelName string, memberName string) {
	if !thisCode.blockHasLineStartingWith(modelName, memberName+",") &&
		!thisCode.blockHasLineStartingWith(modelName, memberName+":") {
		thisCode.insertLineIntoBlockBeforePrefix(modelName, fmt.Sprintf("    %s,", memberName), "}")
	}
}

// handling a relationship, adding it if not in the code already, along with the import of its target model,
// that comes from the given TS library if it's not empty, or from a file next to this one otherwise
func (thisCode *codeFile) addRelationshipIfNeeded(modelName string, rel *Relationship, target IBusinessObjectModel, targetLib string) {
	relName := rel.GetName()
	targetVar := core.PascalToCamel(string(target.GetName()))
	targetType := tsDataTypeName(target)

	thisCode.ensureNamedImport("newRelationship", "newModel")
	thisCode.ensureNamedImport("type Relationship", "newModel")
	from := "./" + targetVar
	if targetLib != "" {
		from = "~/vendor/" + targetLib
	}
	if !thisCode.importedNames()[targetVar] {
		thisCode.addNewBlockAtPosition(fmt.Sprintf("import { %s } from '%s';", targetVar, from), true, "", false, thisCode.findLastImportPosition())
	}
	// the relationship is explicitly typed with the data type of its target, wrapped in an object so that
	// TypeScript resolves it lazily, not with the target model: models can refer to each other, which
	// TypeScript cannot infer
	if !thisCode.importedNames()[targetType] {
		thisCode.addNewBlockAtPosition(fmt.Sprintf("import type { %s } from '%s';", targetType, from), true, "", false, thisCode.findLastImportPosition())
	}

	thisCode.addMemberToModelBlock(modelName, relName)

	// adding the relationship if needed
	declaration := fmt.Sprintf("const %s: Relationship<{ data: %s }, %t> = newRelationship('%s', {", relName, targetType, rel.IsMultiple(), relName)
	if block := thisCode.blocksMap[relName]; block == nil {
		newBlock := thisCode.addNewBlockBeforeBlock(declaration, true, relName, true, modelName)
		newBlock.appendLine("});", true)
	} else {
		// a declaration written by a previous generation is brought up to date: without type arguments, it is
		// replaced as a whole; with another annotation, only the annotation is replaced, so that the formatting of
		// the rest - e.g. the call spread over several lines by a code formatter - is kept
		for _, line := range block.lines {
			if line == nil || !strings.HasPrefix(line.rawline, "const "+relName) {
				continue
			}
			if strings.Contains(line.rawline, "newRelationship<") {
				line.rawline = declaration
			} else if head, rest, found := strings.Cut(line.rawline, "="); found {
				line.rawline = fmt.Sprintf("const %s: Relationship<{ data: %s }, %t> =%s", relName, targetType, rel.IsMultiple(), rest)
				_ = head
			}
			line.content = strings.TrimSpace(line.rawline)
			break
		}
	}

	thisCode.updateLineIntoBlockWithPrefix(relName, fmt.Sprintf("    target: () => %s,", targetVar), "target:", "}")

	if rel.IsMultiple() {
		thisCode.updateLineIntoBlockWithPrefix(relName, "    multiple: true,", "multiple:", "}")
	} else {
		thisCode.updateLineIntoBlockWithPrefix(relName, "    multiple: false,", "multiple: true", "")
	}

	if rel.IsRequiredInDb() || rel.isMandatoryInput() {
		thisCode.updateLineIntoBlockWithPrefix(relName, "    required: true,", "required:", "}")
	} else {
		thisCode.updateLineIntoBlockWithPrefix(relName, "    required: false,", "required: true", "")
	}
}

// adding the type of the data of a model, e.g. "export type Company = ModelData<typeof company>;"
func (thisCode *codeFile) addModelTypeIfNeeded(modelName string, typeName string) {
	// such a line is parsed as being part of the model's block
	for _, block := range thisCode.blocks {
		for _, line := range block.lines {
			if line != nil && strings.HasPrefix(strings.TrimSpace(line.rawline), "export type "+typeName+" ") {
				return
			}
		}
	}

	thisCode.ensureNamedImport("type ModelData", "newModel")
	thisCode.addNewBlockAfterBlock(fmt.Sprintf("export type %s = ModelData<typeof %s>;", typeName, modelName), true, "type:"+typeName, true, modelName)
}

// the names imported with the "import { ... } from" syntax, without their "type" modifier
func (thisCode *codeFile) importedNames() map[string]bool {
	names := map[string]bool{}
	for _, block := range thisCode.blocks {
		if match := namedImportsRegexp.FindStringSubmatch(block.joinedRawLines()); match != nil {
			for _, name := range strings.Split(match[1], ",") {
				name = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(name), "type "))
				if parts := strings.Split(name, " as "); len(parts) == 2 {
					name = strings.TrimSpace(parts[1])
				}
				if name != "" {
					names[name] = true
				}
			}
		}
	}

	return names
}

// the content of the block's lines, on 1 line
func (block *codeBlock) joinedRawLines() string {
	rawlines := []string{}
	for _, line := range block.lines {
		if line != nil && line.isCode && strings.TrimSpace(line.rawline) != "" {
			rawlines = append(rawlines, strings.TrimSpace(line.rawline))
		}
	}

	return strings.Join(rawlines, " ")
}

// making sure the given entry - e.g. "newRelationship" or "type ModelData" - is imported, by adding it to the
// existing import that also imports the "anchor", e.g. "newModel"
func (thisCode *codeFile) ensureNamedImport(entry string, anchor string) {
	if thisCode.importedNames()[strings.TrimPrefix(entry, "type ")] {
		return
	}

	for _, block := range thisCode.blocks {
		match := namedImportsRegexp.FindStringSubmatch(block.joinedRawLines())
		if match == nil || !slices.ContainsFunc(strings.Split(match[1], ","), func(name string) bool {
			return strings.TrimSpace(name) == anchor
		}) {
			continue
		}

		// the import is either on 1 line, or spans several ones, e.g. after a code formatter ran on the file
		if len(block.lines) == 0 {
			continue
		}
		if first := block.lines[0]; first != nil && strings.Contains(first.rawline, "}") {
			end := strings.Index(first.rawline, "}")
			before := strings.TrimRight(first.rawline[:end], " ")
			if !strings.HasSuffix(before, ",") && !strings.HasSuffix(before, "{") {
				before += ","
			}
			first.rawline = before + " " + entry + " " + first.rawline[end:]
			return
		}

		for pos, line := range block.lines {
			if line != nil && strings.HasPrefix(strings.TrimSpace(line.rawline), "}") && pos > 0 {
				previous := block.lines[pos-1]
				if previous == nil {
					return
				}
				indent := previous.rawline[:len(previous.rawline)-len(strings.TrimLeft(previous.rawline, " \t"))]
				if !strings.HasSuffix(strings.TrimSpace(previous.rawline), ",") {
					previous.rawline = strings.TrimRight(previous.rawline, " ") + ","
				}
				block.lines = append(block.lines[:pos], append([]*codeLine{newCodeLine(indent+entry+",", true)}, block.lines[pos:]...)...)
				return
			}
		}
	}
}

// adding an import for an enum
func (thisCode *codeFile) addEnumImport(enumVar string) {
	enumImport := fmt.Sprintf("import * as %s from \"./%s\"", enumVar, enumVar)
	thisCode.addNewBlockAtPosition(enumImport, true, enumVar, false, thisCode.findLastImportPosition())
}

// adding an import for an enum provided by a TS library; if the enum was imported from a local file so far, the import is moved to the library
func (thisCode *codeFile) addEnumImportFromLib(enumVar string, libName string) {
	enumImport := fmt.Sprintf("import { %s } from '~/vendor/%s';", enumVar, libName)

	if block := thisCode.blocksMap[enumVar]; block != nil {
		if first := block.lines[0]; first != nil && strings.HasPrefix(strings.TrimSpace(first.rawline), "import * as") {
			block.lines[0] = newCodeLine(enumImport, true)
		}
		return
	}

	thisCode.addNewBlockAtPosition(enumImport, true, enumVar, false, thisCode.findLastImportPosition())
}

func (thisCode *codeFile) findLastImportPosition() (pos int) {
	for pos = 1; pos < len(thisCode.blocks); pos++ {
		if !strings.HasPrefix(thisCode.blocks[pos].lines[0].rawline, "import ") {
			break
		}
	}

	return
}

// ------------------------------------------------------------------------------------------------
// enum files generation
// ------------------------------------------------------------------------------------------------

func (thisServer *server) generateWebAppEnum(destdir string, enumType string, enumSource IEnumSource, regen bool) {
	filepath := path.Join(tsModelsDir(destdir), "_"+core.PascalToCamel(enumType)+".ts")

	// do we need to (re)generate the file?
	if !regen && core.FileExists(filepath) && core.EnsureModTime(filepath).After(enumSource.getLastMod()) {
		return // the file already exists and is older than our changes in the enum's file
	}

	enum := enumSource.NewEnumValue()

	content := "// Generated by Aldev, do not edit!" + newline
	allTypes := []string{}
	typeDecl := []string{}
	for _, enumVal := range core.GetSortedKeys(enum.Values()) {
		enumLabel := enum.Values()[enumVal]
		enumName := makeEnumName(enumLabel)
		content += fmt.Sprintf("export const %s = %d;", enumName, enumVal) + newline
		allTypes = append(allTypes, fmt.Sprintf("    {value: %s, label: '%s'},", enumName, enumLabel))
		typeDecl = append(typeDecl, fmt.Sprintf("typeof %s", enumName))
	}

	content += "export const Options = [" + newline
	content += strings.Join(allTypes, newline) + newline
	content += "];" + newline
	content += fmt.Sprintf("export type %s = %s;\n", enumType, strings.Join(typeDecl, " | "))

	core.WriteToFile(content, filepath)
	thisServer.Info(fmt.Sprintf("(Re-)generated file %s", filepath))
}

const barrelHEADER = "// Generated by Aldev, do not edit!"

// generating the file exposing the models & enums handled here - those that are provided by a TS library
// vendored in the destination are not, as they must be used from the library, which exposes them as well
func (thisServer *server) generateModelsBarrel(destdir string, generatedModels []string, generatedEnumTypes []string) {
	if len(generatedModels)+len(generatedEnumTypes) == 0 {
		return
	}

	filepath := path.Join(tsModelsDir(destdir), "index.ts")

	// we don't want to overwrite a barrel that has been written by hand
	if core.FileExists(filepath) {
		if first, _, _ := strings.Cut(string(core.ReadFile(filepath, false)), "\n"); first != barrelHEADER {
			thisServer.Warn(fmt.Sprintf("Not generating the barrel, as %s was not generated", filepath))
			return
		}
	}

	lines := []string{barrelHEADER}
	enumNames := []string{}
	for _, enumType := range generatedEnumTypes {
		enumNames = append(enumNames, "_"+core.PascalToCamel(enumType))
	}
	slices.Sort(enumNames)
	for _, enumName := range enumNames {
		lines = append(lines, fmt.Sprintf("export * as %s from './%s';", enumName, enumName))
	}
	slices.Sort(generatedModels)
	for _, modelName := range generatedModels {
		lines = append(lines, fmt.Sprintf("export * from './%s';", modelName))
	}

	core.WriteToFile(strings.Join(lines, newline)+newline, filepath)
	thisServer.Info(fmt.Sprintf("(Re-)generated file %s", filepath))
}

func makeEnumName(label string) string {
	sanitized := ""
	for _, rune := range label {
		switch rune {
		case '-', '(', ')', '&', '.':
			sanitized += " "
		case 'ç':
			sanitized += "c"
		default:
			sanitized += string(rune)
		}
	}

	bits := []string{}
	for _, bit := range strings.Split(sanitized, " ") {
		if bit != "" {
			bits = append(bits, bit)
		}
	}

	return strings.ToUpper(strings.Join(bits, "_"))
}

// ------------------------------------------------------------------------------------------------
// code parsing & generic code editing
// ------------------------------------------------------------------------------------------------

type codeLine struct {
	rawline string
	isCode  bool
	content string
}

func (line *codeLine) with(content string) *codeLine {
	line.content = content
	return line
}

// func newCodeLine(content string, num int, isCode bool) *codeLine {
func newCodeLine(rawline string, isCode bool) *codeLine {
	return &codeLine{
		rawline: rawline,
		isCode:  isCode,
	}
}

type codeBlock struct {
	// we should be able to insert new lines, for new min / max constraints for instance, or new field atoms in the form
	lines []*codeLine
	id    string
}

// how to add a line to a code block
func (block *codeBlock) appendLine(rawline string, isCode bool) *codeBlock {
	block.lines = append(block.lines, newCodeLine(rawline, isCode))
	return block
}

type codeFile struct {
	logging.ILogger // logger for error reporting
	blocks          []*codeBlock
	blocksMap       map[string]*codeBlock // some code blocks mapped with their ID
	current         *codeBlock            // used during the parsing
}

// adding a new block of code after the last one already present
func (thisCode *codeFile) addNewBlock(rawline string, isCode bool, id string, blankBefore bool) *codeBlock {
	return thisCode.addNewBlockAtPosition(rawline, isCode, id, blankBefore, -1)
}

// adding a block after another one
func (thisCode *codeFile) addNewBlockAfterBlock(rawline string, isCode bool, id string, blankBefore bool, blockID string) *codeBlock {
	// finding the targeted block
	blockPos := 0
	for pos, block := range thisCode.blocks {
		if block.id == blockID {
			blockPos = pos + 1
			break
		}
	}

	return thisCode.addNewBlockAtPosition(rawline, isCode, id, blankBefore, blockPos)
}

// adding a block before another one
func (thisCode *codeFile) addNewBlockBeforeBlock(rawline string, isCode bool, id string, blankBefore bool, blockID string) *codeBlock {
	blockPos := len(thisCode.blocks)
	for pos, block := range thisCode.blocks {
		if block.id == blockID {
			blockPos = pos
			break
		}
	}

	return thisCode.addNewBlockAtPosition(rawline, isCode, id, blankBefore, blockPos)
}

// adding a new block of code before the one counted from the end, with indexFromEnd, which must be >= 1;
// if we use indexFromEnd = 1, then we're inserting something before the last code block;
// if we use indexFromEnd = 2, then it's before the before-the-last; etc...
func (thisCode *codeFile) addNewBlockBeforeEndPosition(rawline string, isCode bool, id string, blankBefore bool, indexFromEnd int) *codeBlock {
	return thisCode.addNewBlockAtPosition(rawline, isCode, id, blankBefore, len(thisCode.blocks)-indexFromEnd)
}

// adding a new code block starting with the given line, possibly with an ID; if the given position is > 0,
// then the block is not appended to the others, but inserted between them at the desired position
func (thisCode *codeFile) addNewBlockAtPosition(rawline string, isCode bool, id string, blankBefore bool, pos int) *codeBlock {
	// if there was a block before the one we're starting, we want to get the lines that follows it
	// - like comments - to attach them to the new block
	newBlockNonCodeLines := []*codeLine{}
	if thisCode.current != nil {
		// checking each line of the current block from the end
		for i := len(thisCode.current.lines) - 1; i >= 0; i-- {
			if line := thisCode.current.lines[i]; !line.isCode {
				// if it's non code, it shall be moved from the current block...
				thisCode.current.lines[i] = nil
				// ... to the next block
				newBlockNonCodeLines = append([]*codeLine{line}, newBlockNonCodeLines...)
			} else {
				break
			}
		}
	}

	// new current block
	thisCode.current = &codeBlock{
		lines: newBlockNonCodeLines,
		id:    id,
	}

	// adding a blank line if needed
	if blankBefore {
		thisCode.current.appendLine("", isCode)
	}

	// adding the code line
	thisCode.current.appendLine(rawline, isCode)

	// adding the block
	if pos < 0 {
		// no desired position = just append aftr the other
		thisCode.blocks = append(thisCode.blocks, thisCode.current)
	} else {
		thisCode.blocks = append(thisCode.blocks[:pos], append([]*codeBlock{thisCode.current}, thisCode.blocks[pos:]...)...)
	}

	// mapping the block with it's ID, if one is provided
	if id != "" {
		thisCode.blocksMap[id] = thisCode.current
	}

	// returning the new block
	return thisCode.current
}

// appending a line to the block targeted by the given ID, before the line that starts with the given prefix
func (thisCode *codeFile) insertLineIntoBlockBeforePrefix(blockID string, newLine string, insertBeforePrefix string) {
	if block := thisCode.blocksMap[blockID]; block != nil {
		// finding where to cut the block lines
		var pos int
		for pos = len(block.lines) - 1; pos >= 0; pos-- {
			line := block.lines[pos]
			if line != nil && strings.HasPrefix(line.rawline, insertBeforePrefix) {
				break
			}
		}

		// a code formatter can indent the closing bracket, e.g. when it splits the call over several lines
		if pos < 0 && insertBeforePrefix == "}" {
			for pos = len(block.lines) - 1; pos >= 0; pos-- {
				if line := block.lines[pos]; line != nil && strings.HasPrefix(strings.TrimSpace(line.rawline), insertBeforePrefix) {
					// the new line then follows the indentation of the line before the bracket
					if pos > 0 && block.lines[pos-1] != nil {
						previous := block.lines[pos-1].rawline
						newLine = previous[:len(previous)-len(strings.TrimLeft(previous, " \t"))] + strings.TrimSpace(newLine)
					}
					break
				}
			}
		}

		// inserting the new line at the right position
		if pos >= 0 {
			block.lines = append(block.lines[:pos], append([]*codeLine{newCodeLine(newLine, true).with(strings.TrimSpace(newLine))}, block.lines[pos:]...)...)
		} else {
			thisCode.Error(false, fmt.Sprintf("Could not insert '%s' into block '%s' before '%s'. Block =", newLine, blockID, insertBeforePrefix))
			for _, line := range block.lines {
				thisCode.Error(false, line.rawline)
			}
		}
	} else {
		thisCode.Error(false, "No block found with ID: "+blockID)
	}
}

// // inserting a line to the block targeted by the given ID, immediately after the line that starts with the given prefix
// func (thisCode *codeFile) insertLineIntoBlockAfterPrefix(blockID string, newLine string, insertAfterPrefix string) {
// 	if block := thisCode.blocksMap[blockID]; block != nil {
// 		for pos := 0; pos < len(block.lines); pos++ {
// 			line := block.lines[pos]
// 			if line != nil && strings.HasPrefix(line.rawline, insertAfterPrefix) {
// 				insertPos := pos + 1
// 				block.lines = append(block.lines[:insertPos], append([]*codeLine{newCodeLine(newLine, true)}, block.lines[insertPos:]...)...)
// 				return
// 			}
// 		}
// 		thisCode.Error(fmt.Sprintf("Could not insert '%s' into block '%s' after '%s'.", newLine, blockID, insertAfterPrefix))
// 	} else {
// 		thisCode.Error("No block found with ID: " + blockID)
// 	}
// }

// updating a line that starts with the given prefix, in the block targeted by the given ID;
// if the prefix is not found, a new line is inserted
func (thisCode *codeFile) updateLineIntoBlockWithPrefix(blockID string, newLine string, updateAtPrefix string, insertBeforePrefix string) {
	if block := thisCode.blocksMap[blockID]; block != nil {
		// if the line exists, we update it
		for i, line := range block.lines {
			if line != nil && strings.HasPrefix(line.content, updateAtPrefix) {
				// the existing property may span several lines (e.g. after a code formatter ran on the file),
				// so we find its last line, to replace it as a whole
				last, depth := i, bracketDepth(line.content)
				for last+1 < len(block.lines) && depth > 0 {
					last++
					if next := block.lines[last]; next != nil {
						depth += bracketDepth(next.content)
					}
				}
				if depth != 0 {
					last = i // unbalanced brackets: not touching anything but the first line
				}

				// nothing to do if the property already has the desired value, whatever its formatting
				existing := []string{}
				for _, l := range block.lines[i : last+1] {
					if l != nil {
						existing = append(existing, l.content)
					}
				}
				if normalizeProperty(strings.Join(existing, "")) == normalizeProperty(newLine) {
					return
				}

				// replacing the property, keeping its indentation
				trimmedLine := strings.TrimSpace(newLine)
				line.rawline = line.rawline[:len(line.rawline)-len(strings.TrimLeft(line.rawline, " \t"))] + trimmedLine
				line.content = trimmedLine
				block.lines = append(block.lines[:i+1], block.lines[last+1:]...)
				return
			}
		}

		// aw, seems like we need to insert it
		if insertBeforePrefix != "" {
			thisCode.insertLineIntoBlockBeforePrefix(blockID, newLine, insertBeforePrefix)
		}
	} else {
		thisCode.Error(false, "No block found with ID: "+blockID)
	}
}

// how many more brackets are opened than closed in the given code
func bracketDepth(code string) (depth int) {
	for _, char := range code {
		switch char {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		}
	}

	return
}

// removing what does not matter when comparing 2 property declarations: whitespaces and trailing commas
func normalizeProperty(code string) string {
	code = strings.Join(strings.Fields(code), "")
	code = strings.ReplaceAll(code, ",]", "]")
	code = strings.ReplaceAll(code, ",)", ")")
	code = strings.ReplaceAll(code, ",}", "}")

	return strings.TrimSuffix(code, ",")
}

// tells if the targeted block does have a line with starts with the given prefix, or not
func (thisCode *codeFile) blockHasLineStartingWith(blockID string, prefix string) bool {
	if block := thisCode.blocksMap[blockID]; block != nil {
		for _, line := range block.lines {
			if line != nil && strings.HasPrefix(line.content, prefix) {
				return true
			}
		}
	} else {
		thisCode.Error(false, "No block found with ID: "+blockID)
	}

	return false
}

// appending a line to the current block, creating the latter if absent
func (thisCode *codeFile) addLineToCurrentBlock(rawline string, isCode bool, content string) {
	if thisCode.current == nil {
		// forcing "isCode = false" here, since a block started this way can't be code
		thisCode.addNewBlock(rawline, false, "", false)
	} else {
		thisCode.current.lines = append(thisCode.current.lines, newCodeLine(rawline, isCode).with(content))
	}
}

// main function reading a file into a structure containing code blocks in a organized fashion
func (thisServer *server) parseCode(filepath string) (code *codeFile) {
	// what's gonna be returned
	code = &codeFile{
		ILogger:   thisServer,
		blocks:    []*codeBlock{},
		blocksMap: make(map[string]*codeBlock),
	}

	// If the file does not exist, the parsing is quite straightforward :)
	if !core.FileExists(filepath) {
		return
	}

	// Opening the file
	file, err := os.Open(filepath)
	if err != nil {
		core.PanicMsgIfErr(err, "Could not open file '%s'", filepath)
	}
	defer file.Close()

	// Create a scanner to read the file line by line
	scanner := bufio.NewScanner(file)

	// Scan the file line by line and append to the slice
	counter := 0     // counting the lines, for debug
	comment := false // capturing /* block \n comments */
	for scanner.Scan() {
		counter += 1
		rawline := scanner.Text()
		content := strings.TrimSpace(rawline)

		// if we're starting or continuing a comment block
		if strings.HasPrefix(content, "/*") || comment {
			code.addLineToCurrentBlock(rawline, false, "")
			comment = !strings.HasSuffix(content, "*/") // if no 1-liner block, the commenting continues
			continue
		}

		// else, we're in "normal code"
		switch {
		case content == "" || strings.HasPrefix(content, "//"):
			code.addLineToCurrentBlock(rawline, false, "")

		case strings.HasPrefix(content, "import"):
			// using the import alias as an ID
			importID := ""
			if strings.HasPrefix(content, "import * as _") {
				importID = extractBlockID(content, 12, "from")
			}
			code.addNewBlock(rawline, true, importID, false)

		// case strings.HasPrefix(content, "const") && strings.Contains(content, "fieldAtom("):
		case strings.HasPrefix(rawline, "const"):
			// using what's between "const" and "=" as an ID
			code.addNewBlock(rawline, true, withoutTypeAnnotation(extractBlockID(content, 5, "=")), false)

		// case strings.HasPrefix(content, "export const") && strings.Contains(content, "fieldConfigAtom("):
		case strings.HasPrefix(content, "export const"):
			// using what's between "export const" and "=" as an ID
			code.addNewBlock(rawline, true, withoutTypeAnnotation(extractBlockID(content, 12, "=")), false)

		case strings.HasPrefix(content, "export function"):
			// using what's between "export const" and "=" as an ID
			code.addNewBlock(rawline, true, extractBlockID(content, 15, "("), false)

		default:
			code.addLineToCurrentBlock(rawline, true, content)
		}
	}

	// Check for any errors encountered during scanning
	if err := scanner.Err(); err != nil {
		core.PanicMsgIfErr(err, "Could not scan file '%s'", filepath)
	}

	code.mapEnumsImportedByName()

	return
}

var namedImportsRegexp = regexp.MustCompile(`(?s)^import\s+(?:type\s+)?\{([^}]*)\}`)

// the enums can also be imported by name - e.g. "import { _boStatus, newField } from '~/vendor/goaldr'", possibly on
// several lines - so we make sure we find them thanks to their ID too, in order not to import them twice
func (thisCode *codeFile) mapEnumsImportedByName() {
	for _, block := range thisCode.blocks {
		if len(block.lines) == 0 || block.lines[0] == nil || !strings.HasPrefix(strings.TrimSpace(block.lines[0].rawline), "import ") &&
			!strings.HasPrefix(strings.TrimSpace(block.lines[0].rawline), "import{") {
			continue
		}

		rawlines := []string{}
		for _, line := range block.lines {
			if line != nil {
				rawlines = append(rawlines, strings.TrimSpace(line.rawline))
			}
		}

		if match := namedImportsRegexp.FindStringSubmatch(strings.Join(rawlines, " ")); match != nil {
			for _, name := range strings.Split(match[1], ",") {
				// handling "type _x" and "_x as _y"
				name = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(name), "type "))
				if parts := strings.Split(name, " as "); len(parts) == 2 {
					name = strings.TrimSpace(parts[1])
				}
				if strings.HasPrefix(name, "_") && thisCode.blocksMap[name] == nil {
					thisCode.blocksMap[name] = block
				}
			}
		}
	}
}

// a declared constant can have a type annotation - e.g. "Name: Relationship<...>" - which is not part of its name
func withoutTypeAnnotation(id string) string {
	name, _, _ := strings.Cut(id, ":")

	return strings.TrimSpace(name)
}

// building an ID from a line, starting from an index, and stopping at a given character
func extractBlockID(content string, start int, end string) string {
	// no ID if the line is not formatted as expected, e.g. for a multi-line import, where "from" is on a later line
	if start > len(content) {
		return ""
	}

	endPos := strings.Index(content[start:], end)
	if endPos < 0 {
		return ""
	}

	return strings.TrimSpace(content[start : start+endPos])
}
