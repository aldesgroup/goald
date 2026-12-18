// ------------------------------------------------------------------------------------------------
// Here is the code used for generating the DB list
// ------------------------------------------------------------------------------------------------
package goald

import (
	"fmt"
	"strings"
	"time"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/dbconn"
)

const dbFILExINIT = `// Generated file, do not edit!

import (
	"sync"

	g "github.com/aldesgroup/goald/v2"$$otherImports$$
)

`

const dbTEMPLATE = `// Access to the configured "$$realDbID$$" database

var $$dbID$$DB *g.DB
var $$dbID$$DBOnce sync.Once

func $$DbID$$() *g.DB {
	$$dbID$$DBOnce.Do(func() {
		$$dbID$$DB = g.GetDB("$$realDbID$$")
	})

	return $$dbID$$DB
}
`

const dbFOLDERNAME = "db"
const dbFILE = "db-list.go"

func (thisServer *server) generateDatabasesList(srcdir string) {
	start := time.Now()

	// starting to build the file content, with the same context
	content := `package db`

	// preparing for additional imports
	otherImportsMap := map[string]bool{}

	// adding 1 DB instance per DB schema configured in the server config, if any
	if len(thisServer.config.base().DBServers) > 0 {
		content += dbFILExINIT

		for _, dbConfig := range core.GetSortedValues(thisServer.config.base().DBServers) {
			// otherImportsMap[thisServer.getPackageForDbServerType(dbConfig.Type)] = true
			for _, schemaConfig := range core.GetSortedValues(dbConfig.Schemas) {
				dbParagraph := strings.ReplaceAll(dbTEMPLATE, "$$dbID$$", core.PascalToCamel(string(schemaConfig.Name)))
				dbParagraph = strings.ReplaceAll(dbParagraph, "$$DbID$$", core.ToPascal(string(schemaConfig.Name)))
				dbParagraph = strings.ReplaceAll(dbParagraph, "$$realDbID$$", string(schemaConfig.Name))
				content += dbParagraph + newline
			}
		}
	}

	// adding the necessary imports for the DB packages used
	otherImports := ""
	for _, dbPackage := range core.GetSortedKeys(otherImportsMap) {
		otherImports += fmt.Sprintf("\n\t_ \"github.com/aldesgroup/goald/v2/features/dbconn/%s\"", dbPackage)
	}
	content = strings.ReplaceAll(content, "$$otherImports$$", otherImports)

	// writing to file
	core.WriteToFile(content, srcdir, includePATH, dbFOLDERNAME, dbFILE)
	thisServer.Info(fmt.Sprintf("DB list generated in %s", time.Since(start)))

	// preparing 1 folder for each DB type, with an index file giving access to the DB schema names
	for _, dbType := range thisServer.getAllDbTypes() {
		dbTypeDir := core.EnsureDir(srcdir, includePATH, dbFOLDERNAME, string(dbType))
		core.WriteToFile(thisServer.getDbTypeIndexContent(dbType), dbTypeDir, "index.go")
	}
}

const dbTypeINDEXxHEADER = `// Generated file, do not edit!
package %s
`

const dbTypeINDEXxSCHEMAS = `
import (
	"sync"

	"github.com/aldesgroup/goald/v2"
)

// The actual names of the DB schemas, resolved once and shared by all the DAOs of this package.
var (
%[1]s	schemaNamesOnce sync.Once
)

// to be called by any DAO before using one of the variables above
func resolveSchemaNames() {
	schemaNamesOnce.Do(func() {
%[2]s	})
}
`

// the name of the package-level variable holding the actual name of the DB schema a DB is attached to, in the DAO packages;
// a DB declared as an alias of a schema leads to that schema's variable
func getSchemaVar(db *DB) string {
	return "schema" + core.ToPascal(string(db.schema.Name))
}

// builds the content of the index file of the DAO package for a given DB type
func (thisServer *server) getDbTypeIndexContent(dbType dbconn.DatabaseType) string {
	// listing the DB schemas of this type; aliases are not listed, since they're just other names for these schemas
	schemaNames := map[dbconn.DbSchemaName]bool{}
	for _, dbConfig := range thisServer.config.base().DBServers {
		if dbConfig.Type == dbType {
			for _, schemaConfig := range dbConfig.Schemas {
				schemaNames[schemaConfig.Name] = true
			}
		}
	}

	content := fmt.Sprintf(dbTypeINDEXxHEADER, dbType)
	if len(schemaNames) == 0 {
		return content
	}

	var declarations, resolutions string
	for _, schemaName := range core.GetSortedKeys(schemaNames) {
		varName := "schema" + core.ToPascal(string(schemaName))
		declarations += fmt.Sprintf("\t%s string\n", varName)
		resolutions += fmt.Sprintf("\t\t%s = string(goald.GetDB(\"%s\").Name())\n", varName, schemaName)
	}

	return content + fmt.Sprintf(dbTypeINDEXxSCHEMAS, declarations, resolutions)
}

func (thisServer *server) getAllDbTypes() []dbconn.DatabaseType {
	dbTypes := map[dbconn.DatabaseType]bool{}
	for _, dbServer := range core.GetSortedValues(thisServer.config.base().DBServers) {
		dbTypes[dbServer.Type] = true
	}
	return core.GetSortedKeys(dbTypes)
}
