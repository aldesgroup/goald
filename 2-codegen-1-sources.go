// ------------------------------------------------------------------------------------------------
// Here is the code used to generate the BO sources, which is the static information we can extract
// from using AST/basic code parsing.
// ------------------------------------------------------------------------------------------------
package goald

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"runtime/debug"
	"strings"
	"time"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/utils"
)

const includePATH = "_include"
const boFILExSUFFIX = "--.go"
const sourceFILExSUFFIX = "--src.go"
const registryFILExNAME = "registry.go"
const sourceFOLDERxNAME = "source"

// ------------------------------------------------------------------------------------------------
// Going over all the physical source code files and generating stuff along the way
// ------------------------------------------------------------------------------------------------

// What we find in a package: business objects, and enums
type packageSources struct {
	bos   map[utils.ModelName]*baseBusinessObjectModelSource
	enums map[string]*baseEnumSource
}

type sourcesInCode map[packageName]*packageSources

func (thisServer *server) generateAllSources(srcdir, currentPath string, _ bool, regen bool,
	allSourcesInCodeSoFar sourcesInCode) (codeChanged bool) {
	// we want all the entities we find in the code to build 1 global registry
	allSourcesInCode := allSourcesInCodeSoFar

	// the path we're currently reading at e.g. go/pkg1/pkg2
	readingPath := path.Join(srcdir, currentPath)

	// are we currently dealing with a package with business objects or enums? this is figured out when finding the first one
	currentPackage := packageName(path.Base(currentPath))
	var currentSources *packageSources
	getCurrentSources := func() *packageSources {
		if currentSources == nil {
			// at this point the package should not exist yet, or it means we have 2 packages with the same name
			core.PanicMsgIf(allSourcesInCodeSoFar[currentPackage] != nil, "there are 2 packages named %s which is not allowed!", currentPackage)
			currentSources = &packageSources{
				bos:   map[utils.ModelName]*baseBusinessObjectModelSource{},
				enums: map[string]*baseEnumSource{},
			}
			allSourcesInCodeSoFar[currentPackage] = currentSources
			thisServer.Warn("Found new package " + string(currentPackage))
		}

		return currentSources
	}

	// going through the resources found withing the current directory
	for _, entry := range core.EnsureReadDir(readingPath) {
		if entry.IsDir() {
			// not going into the vendor, nor the git folder obviously
			if entry.Name() != "vendor" && entry.Name() != ".git" {
				// found another directory, let's dive deeper!
				codeChanged = thisServer.generateAllSources(srcdir, path.Join(currentPath, entry.Name()), false, regen, allSourcesInCode) || codeChanged
			}
		} else {
			// found a file containing Business Objects, which must end with boFILExSUFFIX
			if strings.HasSuffix(entry.Name(), boFILExSUFFIX) {
				// getting the business object entry for the registry, from the current file
				if source := thisServer.getSourceFromFile(srcdir, currentPath, entry.Name()); source != nil {
					// checking the biz obj / file naming
					if expected := core.PascalToKebab(string(source.modelName)) + boFILExSUFFIX; expected != entry.Name() {
						core.PanicMsg("The business object's name should be the file name Pascal-cased, i.e. we should have: "+
							"%s in file %s, "+
							"or %s in file %s",
							source.modelName, expected,
							core.KebabToPascal(strings.Replace(entry.Name(), boFILExSUFFIX, "", 1)), entry.Name(),
						)
					}

					// checking the unicity of each biz obj name
					if getCurrentSources().bos[source.modelName] != nil {
						core.PanicMsg("We can't have 2 business objects with the same name '%s'."+
							" This would lead to the same REST path. You have to rename one.", source.modelName)
					} else {
						// adding one more BO to our list
						getCurrentSources().bos[source.modelName] = source

						// generating the corresponding source file, if it doesn't exist yet
						codeChanged = thisServer.genSourceFile(srcdir, source, regen) || codeChanged
					}
				} else {
					thisServer.Error(false, "No business object found in file "+entry.Name())
				}
			}

			// found a file that may declare enums
			if isEnumCandidateFile(currentPath, entry.Name()) {
				fileEnums := thisServer.getEnumSourcesFromFile(srcdir, currentPath, entry.Name())
				for _, source := range fileEnums {
					// outside of the goald package, each enum must live in its own enum-this-name.go file
					if expected := "enum-" + core.PascalToKebab(source.enumName) + ".go"; !source.isInGoald() && (entry.Name() != expected || len(fileEnums) > 1) {
						core.PanicMsg("Outside of the goald package, each enum must be alone in a file named after it: "+
							"enum '%s' should be declared alone in file %s, not in %s (which declares %d enum(s))",
							source.enumName, expected, entry.Name(), len(fileEnums))
					}

					// checking the unicity of each enum name, as this would lead to the same TS file
					for _, otherSources := range allSourcesInCode {
						if otherSources.enums[source.enumName] != nil {
							core.PanicMsg("We can't have 2 enums with the same name '%s'. You have to rename one.", source.enumName)
						}
					}

					// adding one more enum to our list
					getCurrentSources().enums[source.enumName] = source
				}

				// generating the corresponding source file - 1 per Go file declaring enums - if it doesn't exist yet
				if len(fileEnums) > 0 {
					codeChanged = thisServer.genEnumSourceFile(srcdir, fileEnums, regen) || codeChanged
				}
			}
		}
	}

	// if we're at root here, this means we've browsed through all the code already,
	// and can now decide to (re-)generate the object registry - or not
	if currentPath == "." {
		codeChanged = thisServer.writeRegistryFilesIfNeeded(srcdir, regen, allSourcesInCode) || codeChanged
	}

	return
}

// ------------------------------------------------------------------------------------------------
// utility functions
// ------------------------------------------------------------------------------------------------

func (thisServer *server) getSourceFromFile(srcdir, currentPath, boFileName string) (source *baseBusinessObjectModelSource) {
	// controlling the file
	filename := path.Join(srcdir, currentPath, boFileName)
	stat, errStat := os.Stat(filename)
	core.PanicMsgIfErr(errStat, "Could not check the modification time for file '%s'", filename)

	// parsing the file to get the AST (Abstract Syntax Tree)
	file, errParse := parser.ParseFile(token.NewFileSet(), filename, nil, 0)
	core.PanicMsgIfErr(errParse, "Error while parsing '%s'", filename)

	// going through the declarations in the file
	for _, node := range file.Decls {
		// in particular the generic declarations - as opposed to functions or bad declarations
		switch genDecl := node.(type) {
		case *ast.GenDecl:
			// going through the "specs" in the current declaration
			for _, spec := range genDecl.Specs {
				// stopping for declarations of type "type"
				switch typeSpec := spec.(type) {
				case *ast.TypeSpec:
					// more precisely, stopping for "struct" declarations
					switch objType := typeSpec.Type.(type) {
					case *ast.StructType, *ast.InterfaceType:
						if source == nil {
							_, isInterface := objType.(*ast.InterfaceType)
							source = &baseBusinessObjectModelSource{
								lastMod: stat.ModTime(), srcPath: currentPath,
								modelName: utils.ModelName(typeSpec.Name.Name),
								intrface:  isInterface,
							}
							for _, imp := range file.Imports {
								source.imports = append(source.imports, strings.Trim(imp.Path.Value, "\"`"))
							}
						} else {
							core.PanicMsg("More than one struct declared in the BusinessObject file '%s'!", filename)
						}
					}
				}
			}
		}
	}

	return
}

// an enum can be declared in any Go file, except in the tests, and in the generated code
func isEnumCandidateFile(currentPath, filename string) bool {
	return strings.HasSuffix(filename, ".go") && !strings.HasSuffix(filename, "_test.go") &&
		!strings.Contains("/"+currentPath+"/", "/"+includePATH+"/")
}

// An enum is an exported type declared as an int, that has the methods making it a goald.IEnum: String(), Val() and Values(),
// as value-receiver methods, declared in the same file as the type. The sources found are returned in the order of the file.
func (thisServer *server) getEnumSourcesFromFile(srcdir, currentPath, filename string) (sources []*baseEnumSource) {
	// controlling the file
	filepath := path.Join(srcdir, currentPath, filename)
	content, errRead := os.ReadFile(filepath)
	core.PanicMsgIfErr(errRead, "Could not read file '%s'", filepath)

	// most of the files have nothing to do with enums, which is quickly checked before parsing them
	if !strings.Contains(string(content), "Values() map[int]string") {
		return
	}

	stat, errStat := os.Stat(filepath)
	core.PanicMsgIfErr(errStat, "Could not check the modification time for file '%s'", filepath)

	// parsing the file to get the AST (Abstract Syntax Tree)
	file, errParse := parser.ParseFile(token.NewFileSet(), filepath, content, 0)
	core.PanicMsgIfErr(errParse, "Error while parsing '%s'", filepath)

	// the value-receiver methods of each type
	methods := map[string]map[string]bool{}
	for _, node := range file.Decls {
		if funcDecl, ok := node.(*ast.FuncDecl); ok && funcDecl.Recv != nil && len(funcDecl.Recv.List) == 1 {
			if receiver, ok := funcDecl.Recv.List[0].Type.(*ast.Ident); ok {
				if methods[receiver.Name] == nil {
					methods[receiver.Name] = map[string]bool{}
				}
				methods[receiver.Name][funcDecl.Name.Name] = true
			}
		}
	}

	// the enum types
	for _, node := range file.Decls {
		if genDecl, ok := node.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok && !typeSpec.Assign.IsValid() && ast.IsExported(typeSpec.Name.Name) {
					if underlying, ok := typeSpec.Type.(*ast.Ident); ok && underlying.Name == "int" {
						if typeMethods := methods[typeSpec.Name.Name]; typeMethods["String"] && typeMethods["Val"] && typeMethods["Values"] {
							sources = append(sources, &baseEnumSource{
								lastMod: stat.ModTime(), srcPath: currentPath,
								enumName: typeSpec.Name.Name,
								goFile:   filename,
							})
						}
					}
				}
			}
		}
	}

	return
}

func (thisServer *server) getModelFromFile(srcdir, currentPath, boFileName string) IBusinessObjectModel {
	return modelFor(thisServer.getSourceFromFile(srcdir, currentPath, boFileName).GetName(), true)
}

// ------------------------------------------------------------------------------------------------
// generating the source (*--src.go) files
// ------------------------------------------------------------------------------------------------

const sourceFileTemplateBase = `// Generated file, do not edit!
package %[1]s

import (
	%[3]s
)%[8]s

type %[5]sModelSource struct {
	%[7]sIBusinessObjectModelSource
}

func For%[5]s(srcPath, lastMod string) %[7]sIBusinessObjectModelSource {
	return &%[5]sModelSource{IBusinessObjectModelSource: %[7]sNewBusinessObjectModelSource(srcPath, "%[5]s", lastMod)%[4]s}
}
`

const sourceFileTemplateConcrete = `
func (this *%[5]sModelSource) NewObject() any {
	return &%[6]s%[5]s{}
}

func (this *%[5]sModelSource) NewSlice() any {
	return &[]*%[6]s%[5]s{}
}

func (this *%[5]sModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*%[6]s%[5]s)
	*s = append(*s, bObj.(*%[6]s%[5]s))
	return s
}
`

const sourceFileTemplateInterface = `
func (this *%[5]sModelSource) NewObject() any {
	panic("NewObject cannot be called for an interface!")
}

func (this *%[5]sModelSource) NewSlice() any {
	panic("NewSlice cannot be called for an interface!")
}

func (this *%[5]sModelSource) AppendToSlice(slicePtr any, bObj any) any {
	panic("AppendToSlice cannot be called for an interface!")
}
`

func (thisServer *server) genSourceFile(srcdir string, source *baseBusinessObjectModelSource, regen bool) (codeChanged bool) {
	// the source filename - the "source" folder lives as a sibling of the "model" folder,
	// inside the feature package's folder in the "_include" directory
	var sourceFilename, sourceFilePkg, importPkg, goaldPkg, extra string
	if source.isInGoald() {
		sourceFilename = path.Join(srcdir, core.PascalToKebab(string(source.modelName))+xtdFILExSUFFIX)
		sourceFilePkg = "goald"
		extra = `

// -----------------------------------------------------------------------------
// The SOURCE part
// -----------------------------------------------------------------------------`
	} else {
		sourceFilename = path.Join(srcdir, includePATH, path.Base(source.srcPath), sourceFOLDERxNAME,
			core.PascalToKebab(string(source.modelName))+sourceFILExSUFFIX)
		sourceFilePkg = sourceFOLDERxNAME
		importPkg = path.Join(getCurrentSourceModule(), source.srcPath)
		goaldPkg = "goald."
	}

	// does it exist?
	if !core.FileExists(sourceFilename) || (regen && !source.isInGoald()) {
		thisServer.Info(fmt.Sprintf("Will generate source: %s", sourceFilename))
		content := sourceFileTemplateBase
		asInterface := ""
		toImport := map[string]bool{}
		if !source.isInGoald() {
			toImport["\""+"github.com/aldesgroup/goald/v2"+"\""] = true
		} else {
			toImport["//$$imports$$"] = true
		}
		if source.isInterface() {
			content += sourceFileTemplateInterface
			asInterface = ".AsInterface()"
		} else {
			content += sourceFileTemplateConcrete
			if !source.isInGoald() {
				toImport["\""+importPkg+"\""] = true
			}
		}
		content = fmt.Sprintf(content,
			sourceFilePkg,            // 1
			getCurrentSourceModule(), // 2
			strings.Join(core.GetSortedKeys(toImport), newline), // 3
			asInterface,      // 4
			source.GetName(), // 5
			core.IfThenElse(importPkg != "", path.Base(importPkg)+".", ""), // 6
			goaldPkg, // 7
			extra,    // 8
		)

		core.WriteToFile(content, sourceFilename)

		return true
	}

	return false
}

// ------------------------------------------------------------------------------------------------
// generating the enum source (*--enum-src.go) files
// ------------------------------------------------------------------------------------------------

const enumSourceFILExSUFFIX = sourceFILExSUFFIX // no clash with the BO sources, as these come from files ending with "--.go"

const enumSourceFileHeaderTemplate = `// Generated file, do not edit!
package %[1]s
%[2]s`

const enumSourceTemplate = `
type %[1]sEnumSource struct {
	%[2]sIEnumSource
}

func ForEnum%[1]s(srcPath, lastMod string) %[2]sIEnumSource {
	return &%[1]sEnumSource{IEnumSource: %[2]sNewEnumSource(srcPath, "%[1]s", lastMod)}
}

func (this *%[1]sEnumSource) NewEnumValue() %[2]sIEnum {
	return %[3]s%[1]s(0)
}
`

// Generates the source file for all the enums declared in 1 Go file: 1 source file per Go file, named after it,
// e.g. enum-this-name--src.go for enum-this-name.go, or many-enums--src.go for many-enums.go
func (thisServer *server) genEnumSourceFile(srcdir string, sources []*baseEnumSource, regen bool) (codeChanged bool) {
	first := sources[0]

	sourceBaseName := strings.TrimSuffix(first.goFile, ".go")

	// the enums of goald's root package get their source in the same package; the others in the "source" folder,
	// which lives as a sibling of the "model" folder, inside the feature package's folder in the "_include" directory
	var sourceFilename, sourceFilePkg, imports, goaldPkg, enumPkg string
	if first.isInGoald() {
		sourceFilename = path.Join(srcdir, sourceBaseName+enumSourceFILExSUFFIX)
		sourceFilePkg = "goald"
	} else {
		sourceFilename = path.Join(srcdir, includePATH, path.Base(first.srcPath), sourceFOLDERxNAME, sourceBaseName+enumSourceFILExSUFFIX)
		sourceFilePkg = sourceFOLDERxNAME
		importPkg := path.Join(getCurrentSourceModule(), first.srcPath)
		imports = newline + "import (" + newline + "\t\"github.com/aldesgroup/goald/v2\"" + newline + "\t\"" + importPkg + "\"" + newline + ")" + newline
		goaldPkg = "goald."
		enumPkg = path.Base(importPkg) + "."
	}

	// does it exist?
	if !core.FileExists(sourceFilename) || (regen && !first.isInGoald()) {
		thisServer.Info(fmt.Sprintf("Will generate enum source: %s", sourceFilename))

		content := fmt.Sprintf(enumSourceFileHeaderTemplate, sourceFilePkg, imports)
		for _, source := range sources {
			content += fmt.Sprintf(enumSourceTemplate, source.enumName, goaldPkg, enumPkg)
		}

		core.WriteToFile(content, sourceFilename)

		return true
	}

	return false
}

// ------------------------------------------------------------------------------------------------
// Finding the other modules' packages used by the business objects of a package
// ------------------------------------------------------------------------------------------------

// the "_include" package found - or not: "" - for each package imported by the business objects' files
var includePackageCache = map[string]string{}

// Returns, sorted, the import paths of the registries of the packages from other modules that are imported by the files declaring
// the business objects of the given package. E.g.: for the package "github.com/aldesgroup/goald/v2/features/accessmgt", we look for
// "github.com/aldesgroup/goald/v2/_include/accessmgt", and only return it if it actually exists and has a registry.
func (thisServer *server) getUsedIncludePackages(srcdir string, sourcesInPackage *packageSources) []string {
	result := map[string]bool{}

	for _, source := range sourcesInPackage.bos {
		for _, importPath := range source.imports {
			if includePkg := thisServer.getIncludePackageFor(srcdir, importPath); includePkg != "" {
				result[includePkg] = true
			} else {
			}
		}
	}

	return core.GetSortedKeys(result)
}

// Returns the registry package corresponding to the given imported package, or "" if there's none, in particular
// if the imported package is not in another module than the current one.
func (thisServer *server) getIncludePackageFor(srcdir, importPath string) string {
	if includePkg, found := includePackageCache[importPath]; found {
		return includePkg
	}

	includePackageCache[importPath] = ""

	// the module providing the imported package is one of our dependencies; the longest match is the right one
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	module := ""
	for _, dep := range buildInfo.Deps {
		if (importPath == dep.Path || strings.HasPrefix(importPath, dep.Path+"/")) && len(dep.Path) > len(module) {
			module = dep.Path
		}
	}
	if module == "" || strings.Contains(importPath, "/"+includePATH+"/") {
		return ""
	}

	// the registry is where the imported package's source is, in the "_include" folder at the root of the module
	pkgPath := strings.TrimPrefix(strings.TrimPrefix(importPath, module), "/")
	if pkgPath == "" {
		return "" // the root package of a module is not a feature package
	}

	// computing and caching the include package for future reference
	includePackageCache[importPath] = path.Join(module, includePATH, path.Base(pkgPath))

	// // making sure that it really exists - the module might very well use some packages without any business object
	// absSrcdir, errAbs := filepath.Abs(srcdir)
	// core.PanicMsgIfErr(errAbs, "Could not get the absolute path of '%s'", srcdir)
	// if foundPkg, errImport := build.Import(includePkg, absSrcdir, build.FindOnly); errImport == nil &&
	// 	core.FileExists(path.Join(foundPkg.Dir, registryFILExNAME)) {
	// 	includePackageCache[importPath] = includePkg
	// }

	return includePackageCache[importPath]
}

// ------------------------------------------------------------------------------------------------
// Writing the registry file
// ------------------------------------------------------------------------------------------------

const goaldIMPORT = "g \"github.com/aldesgroup/goald/v2\""
const registryFileTemplate1 = `// Generated file, do not edit!
package %s
`
const registryFileTemplate2 = `import (
	` + goaldIMPORT + `
%s
)`

const registryFileTemplate3 = `
func init() {
%s
}
`

func (thisServer *server) writeRegistryFilesIfNeeded(srcdir string, regen bool, allSourcesInCode sourcesInCode) (codeChanged bool) {
	// do we need to regenerate the object registry at the current path?
	needRegen := regen

	// the needed DB connections
	neededDBs := map[string]bool{}

	// iterating over all the packages we've found
	for currentPackage, sourcesInPackage := range allSourcesInCode {
		// let's check the current sources in code, the ones coded right now
		for modelName, sourceInCode := range sourcesInPackage.bos {
			sourceInRegistry := sourceRegistry.items[modelName]
			if sourceInRegistry == nil {
				thisServer.Info(fmt.Sprintf("Business object '%s' has appeared since the last generation!", modelName))
				needRegen = true
			} else if sourceInRegistry.getLastMod().Before(sourceInCode.getLastMod()) {
				thisServer.Info(fmt.Sprintf("Business object '%s' has changed since the last generation!", modelName))
				needRegen = true
			}

			// taking the opportunity to check for the needed DB connections, if there's any info about it yet
			if model := modelFor(modelName, false); model != nil {
				if db := model.getInDB(); db != nil && db.schema != nil {
					neededDBs[string(db.schema.DbServer.Type)] = true
				}
			}
		}

		// same for the enums
		for enumName, sourceInCode := range sourcesInPackage.enums {
			sourceInRegistry := getEnumSource(enumName)
			if sourceInRegistry == nil {
				thisServer.Info(fmt.Sprintf("Enum '%s' has appeared since the last generation!", enumName))
				needRegen = true
			} else if sourceInRegistry.getLastMod().Before(sourceInCode.getLastMod()) {
				thisServer.Info(fmt.Sprintf("Enum '%s' has changed since the last generation!", enumName))
				needRegen = true
			}
		}

		// if we're not doing regen because of added or changed biz objs or enums,
		// maybe we have to because of deleted ones!
		if !needRegen {
			for modelName, source := range sourceRegistry.items {
				if source.getModule() == getCurrentSourceModuleName() &&
					source.getSrcPathName() == string(currentPackage) &&
					sourcesInPackage.bos[modelName] == nil {

					needRegen = true

					thisServer.Info(fmt.Sprintf("Business object '%s' has disappeared since the last generation!", modelName))

					break
				}
			}
		}
		if !needRegen {
			enumRegistry.mx.Lock()
			for enumName, source := range enumRegistry.items {
				if source.getModule() == getCurrentSourceModuleName() &&
					source.getSrcPathName() == string(currentPackage) &&
					sourcesInPackage.enums[enumName] == nil {

					needRegen = true

					thisServer.Info(fmt.Sprintf("Enum '%s' has disappeared since the last generation!", enumName))

					break
				}
			}
			enumRegistry.mx.Unlock()
		}

		// and maybe the TS libraries providing our models & enums are not the ones that were registered
		if !needRegen && getTSLibs(getCurrentSourceModuleName()) != codegenTSLibs {
			needRegen = true

			thisServer.Info("The TS libraries providing the models & enums have changed since the last generation!")
		}

		// are we dealing with the goald package here?
		isInGoald := currentPackage == "." && getCurrentSourceModuleName() == "goald"

		// the packages of other modules - e.g. goald's accessmgt - that the business objects of this package use must have
		// their registry imported too, or their models would be known without their sources; the registry of this package is
		// the place to do it, since it's imported by the main package
		usedIncludes := []string{}
		if !isInGoald {
			usedIncludes = thisServer.getUsedIncludePackages(srcdir, sourcesInPackage)
		}

		// and maybe the registry misses some of these
		if !needRegen && len(usedIncludes) > 0 {
			currentRegistry, _ := os.ReadFile(path.Join(srcdir, includePATH, string(currentPackage), registryFILExNAME))
			for _, usedInclude := range usedIncludes {
				if !strings.Contains(string(currentRegistry), "\""+usedInclude+"\"") {
					needRegen = true

					thisServer.Info(fmt.Sprintf("The registry of package '%s' misses the import of '%s'!", currentPackage, usedInclude))

					break
				}
			}
		}

		// now let's write the registry file, if needed, and if we're at root
		if nbEntries := len(sourcesInPackage.bos) + len(sourcesInPackage.enums); nbEntries > 0 && needRegen {
			// gathering the biz objs & enums in order
			registrationLines := []string{fmt.Sprintf("\t%sIn(\"%s\")", core.IfThenElse(isInGoald, "", "g."), getCurrentSourceModuleName())}

			// the TS libraries providing this module's models & enums, if any, according to the aldev config
			if codegenTSLibs != (tsLibs{}) {
				registrationLines = append(registrationLines,
					fmt.Sprintf("\t\tWithTSLib(\"%s\", \"%s\")", codegenTSLibs.web, codegenTSLibs.native))
			}

			// and the imports, but only once per import, hence the map
			imports := map[string]bool{}
			imports["\""+path.Join(string(getCurrentSourceModule()), includePATH, string(currentPackage), sourceFOLDERxNAME)+"\""] = true

			// going over all the business object sources
			for _, source := range core.GetSortedValues(sourcesInPackage.bos) {
				// adding 1 registration line per business object
				registrationLines = append(registrationLines,
					fmt.Sprintf("%sRegister(%sFor%s(\"%s\", \"%s\"))", "\t\t", core.IfThenElse(isInGoald, "", "source."),
						source.modelName, source.srcPath, source.getLastMod().Add(time.Second).Format(time.RFC3339)),
				)
			}

			// going over all the enum sources
			for _, source := range core.GetSortedValues(sourcesInPackage.enums) {
				// adding 1 registration line per enum
				registrationLines = append(registrationLines,
					fmt.Sprintf("%sRegisterEnum(%sForEnum%s(\"%s\", \"%s\"))", "\t\t", core.IfThenElse(isInGoald, "", "source."),
						source.enumName, source.srcPath, source.getLastMod().Add(time.Second).Format(time.RFC3339)),
				)
			}

			// the registries of the other modules' packages used by the business objects
			for _, usedInclude := range usedIncludes {
				imports["_ \""+usedInclude+"\""] = true
			}

			// the model package and the DB connections are only needed for the business objects
			if len(sourcesInPackage.bos) > 0 {
				imports["_ \""+path.Join(string(getCurrentSourceModule()), includePATH, string(currentPackage), modelFOLDERxNAME)+"\""] = true
				for dbFolder := range neededDBs {
					imports["_ \""+path.Join(string(getCurrentSourceModule()), includePATH, dbFOLDERNAME, dbFolder)+"\""] = true
				}
			}

			// which file? well it depends where we are
			if isInGoald {
				// which content?
				content := fmt.Sprintf(registryFileTemplate1+registryFileTemplate3,
					"goald", strings.Join(registrationLines, "."+newline))

				// writing to the file, within goald
				core.WriteToFile(content, path.Join(srcdir, registryFILExNAME))

			} else {
				// which content?
				content := fmt.Sprintf(registryFileTemplate1+registryFileTemplate2+registryFileTemplate3,
					string(currentPackage), strings.Join(core.GetSortedKeys(imports), newline), strings.Join(registrationLines, "."+newline))

				// writing to the file
				core.WriteToFile(content, path.Join(srcdir, includePATH, string(currentPackage), registryFILExNAME))

				if len(sourcesInPackage.bos) > 0 {
					// since we're importing the /model package, we make sure this package can be imported, i.e. it exists and has an index.go file
					core.WriteStringToFile(path.Join(srcdir, includePATH, string(currentPackage), modelFOLDERxNAME, "index.go"),
						"// Generated file, do not edit!"+newline+"package model")
				} else {
					// nothing in the code imports the registry of a package that only has enums, so the main package must
					thisServer.Warn(fmt.Sprintf("Package '%s' only has enums: make sure your main package imports \"%s\"",
						currentPackage, path.Join(string(getCurrentSourceModule()), includePATH, string(currentPackage))))
				}
			}

			codeChanged = true
		}
	}

	return
}
