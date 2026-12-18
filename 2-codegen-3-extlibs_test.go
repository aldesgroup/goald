package goald

import (
	"log/slog"
	"os"
	"path"
	"strings"
	"testing"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/logging"
)

func newTestServer() *server {
	return &server{ILogger: logging.NewLogger(slog.LevelWarn, "test", logging.LoggingTypeTEXT, false)}
}

func TestTsLibProviding(t *testing.T) {
	In("some-lib").WithTSLib("somelibr", "somelibn")
	In("web-only-lib").WithTSLib("webonlyr", "")

	if got := tsLibProviding("some-lib", true); got != "somelibr" {
		t.Errorf("web lib: got %q", got)
	}
	if got := tsLibProviding("some-lib", false); got != "somelibn" {
		t.Errorf("native lib: got %q", got)
	}
	if got := tsLibProviding("web-only-lib", false); got != "" {
		t.Errorf("no native lib registered, got %q", got)
	}
	if got := tsLibProviding("unregistered", true); got != "" {
		t.Errorf("no lib registered, got %q", got)
	}
	if got := tsLibProviding(getCurrentSourceModuleName(), true); got != "" {
		t.Errorf("the current module is never provided by a lib, got %q", got)
	}
}

func TestEnumSources(t *testing.T) {
	dir := t.TempDir()
	content := `package pkg

type Color int

func (c Color) String() string        { return "" }
func (c Color) Val() int              { return int(c) }
func (c Color) Values() map[int]string { return nil }

type hidden int

func (c hidden) String() string        { return "" }
func (c hidden) Val() int              { return int(c) }
func (c hidden) Values() map[int]string { return nil }

type PtrEnum int

func (c *PtrEnum) String() string        { return "" }
func (c *PtrEnum) Val() int              { return int(c) }
func (c *PtrEnum) Values() map[int]string { return nil }

type Incomplete int

func (c Incomplete) Values() map[int]string { return nil }

type Size int

func (c Size) String() string        { return "" }
func (c Size) Val() int              { return int(c) }
func (c Size) Values() map[int]string { return nil }
`
	if err := os.WriteFile(path.Join(dir, "enums.go"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	sources := newTestServer().getEnumSourcesFromFile(dir, ".", "enums.go")
	names := []string{}
	for _, source := range sources {
		names = append(names, source.GetName())
	}
	if strings.Join(names, ",") != "Color,Size" {
		t.Errorf("unexpected enums found: %v", names)
	}

	if isEnumCandidateFile("_include/pkg", "enums.go") || isEnumCandidateFile(".", "enums_test.go") || !isEnumCandidateFile("features/pkg", "enums.go") {
		t.Errorf("unexpected enum candidate files")
	}

	// the enum registry is not the business object one, and tells where the enums are from
	In("some-lib").RegisterEnum(NewEnumSource("features/pkg", "Shape", "2026-12-14T10:00:00+01:00"))
	if source := getEnumSource("Shape"); source == nil || source.getModule() != "some-lib" || source.getSrcPathName() != "pkg" {
		t.Errorf("enum not properly registered: %v", source)
	}
	if sourceRegistry.items["Shape"] != nil {
		t.Errorf("an enum must not be in the business object sources registry")
	}
	if getEnumSource("Unknown") != nil {
		t.Errorf("unknown enum found")
	}
}

func TestEnumImportsFromLib(t *testing.T) {
	file := path.Join(t.TempDir(), "model.ts")
	content := `import {
	_boStatus,
	newField,
	newModel,
} from '~/vendor/goaldr';
import * as _systemType from './_systemType';
import { _country as _c } from '~/vendor/goaldr';

export const model = newModel('/rest/model', {
});
`
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	code := newTestServer().parseCode(file)

	// already imported by name: nothing to add
	blocks := len(code.blocks)
	code.addEnumImportFromLib("_boStatus", "goaldr")
	code.addEnumImportFromLib("_c", "goaldr")
	if len(code.blocks) != blocks {
		t.Errorf("enums imported by name were imported again")
	}

	// imported from a local file so far: now imported from the lib
	code.addEnumImportFromLib("_systemType", "emeraldr")
	if got := code.blocksMap["_systemType"].lines[0].rawline; got != "import { _systemType } from '~/vendor/emeraldr';" {
		t.Errorf("local import not moved to the lib: %q", got)
	}

	// not imported at all
	code.addEnumImportFromLib("_principalKind", "goaldr")
	if code.blocksMap["_principalKind"] == nil || len(code.blocks) != blocks+1 {
		t.Errorf("missing import not added")
	}
}

func TestModelsBarrel(t *testing.T) {
	dest := t.TempDir()
	srv := newTestServer()

	srv.generateModelsBarrel(dest, []string{"user", "address"}, []string{"PrincipalKind", "BoStatus"})

	barrel := path.Join(tsModelsDir(dest), "index.ts")
	got, err := os.ReadFile(barrel)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		barrelHEADER,
		"export * as _boStatus from './_boStatus';",
		"export * as _principalKind from './_principalKind';",
		"export * from './address';",
		"export * from './user';",
		"",
	}, "\n")
	if string(got) != want {
		t.Errorf("unexpected barrel:\n%s", got)
	}

	// a barrel written by hand is left alone
	if err := os.WriteFile(barrel, []byte("export const mine = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv.generateModelsBarrel(dest, []string{"user"}, nil)
	if got, _ := os.ReadFile(barrel); string(got) != "export const mine = 1;\n" {
		t.Errorf("hand-written barrel overwritten: %s", got)
	}
}

func TestEnumSourceFiles(t *testing.T) {
	if getCurrentSourceModuleName() != "goald" {
		t.Skip("goald's root package is only handled from goald")
	}

	dir := t.TempDir()
	srv := newTestServer()
	newSource := func(name, goFile string) *baseEnumSource {
		return &baseEnumSource{baseSource: baseSource{srcPath: "."}, enumName: name, goFile: goFile}
	}

	// several enums in 1 file: 1 source file, named after the Go file
	srv.genEnumSourceFile(dir, []*baseEnumSource{newSource("Color", "many-enums.go"), newSource("Size", "many-enums.go")}, false)
	content, err := os.ReadFile(path.Join(dir, "many-enums--src.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "ForEnumColor") || !strings.Contains(string(content), "ForEnumSize") {
		t.Errorf("both enums should be in the same source file:\n%s", content)
	}

	// 1 enum alone in its own file: the source file is named after this file
	srv.genEnumSourceFile(dir, []*baseEnumSource{newSource("ThisName", "enum-this-name.go")}, false)
	if !core.FileExists(path.Join(dir, "enum-this-name--src.go")) {
		t.Errorf("source file for a single enum not found")
	}
}

func TestRelationshipsInModelFile(t *testing.T) {
	file := path.Join(t.TempDir(), "employeeData.ts")
	original := "import {\n\tnewField,\n\tnewModel,\n} from '~/vendor/goaldr';\n\nconst Name = newField('Name', {\n\tinitialValue: '',\n});\n\nexport const employeeData = newModel('/rest/employeedata', {\n\tName,\n});\n"
	if err := os.WriteFile(file, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := newTestServer()
	rel := &Relationship{businessObjectProperty: businessObjectProperty{name: "Company", requiredInDb: true}}
	generate := func() string {
		code := srv.parseCode(file)
		code.addRelationshipIfNeeded("employeeData", rel, &businessObjectModel{name: "Company"}, "")
		code.addModelTypeIfNeeded("employeeData", "EmployeeDataAsType")
		lines := []string{}
		for _, block := range code.blocks {
			for _, line := range block.lines {
				if line != nil {
					lines = append(lines, line.rawline)
				}
			}
		}
		content := strings.Join(lines, "\n") + "\n"
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return content
	}

	got := generate()
	for _, want := range []string{
		"\tnewRelationship,\n\ttype Relationship,\n\ttype ModelData,\n} from '~/vendor/goaldr';",
		"import { company } from './company';",
		"import type { CompanyAsType } from './company';",
		"const Company: Relationship<{ data: CompanyAsType }, false> = newRelationship('Company', {\n    target: () => company,\n    required: true,\n});",
		"    Company,\n});",
		"export type EmployeeDataAsType = ModelData<typeof employeeData>;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	// the relationship is declared before the model using it, and generating again changes nothing
	if strings.Index(got, "const Company") > strings.Index(got, "export const employeeData") {
		t.Errorf("relationship declared after the model:\n%s", got)
	}
	if again := generate(); again != got {
		t.Errorf("not idempotent:\n%s", again)
	}
}
