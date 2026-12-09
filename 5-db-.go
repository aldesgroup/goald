package goald

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/features/dbconn"
	"github.com/aldesgroup/goald/features/logging"
)

// ------------------------------------------------------------------------------------------------
// Listing the DB types Goald can handle
// ------------------------------------------------------------------------------------------------

const (
	// DbTypeSQLSERVER  = "sqlserver"
	DbTypePOSTGRESQL dbconn.DatabaseType = "postgresql"
)

var allDbTypes = []dbconn.DatabaseType{
	// DbTypeSQLSERVER,
	DbTypePOSTGRESQL,
}

// ------------------------------------------------------------------------------------------------
// Describing how a DB adapter should behave
// ------------------------------------------------------------------------------------------------

// Helps adapt to several types of SQL databases
type iDBAdapter interface {
	// DB server-related methods
	DatabaseType() dbconn.DatabaseType                                                                           // the type of DB this adapter is for - should match what's configured in aldev config
	DriverName() string                                                                                          // the name of the driver to use for this DB type
	ConnectionString(dbConfig *dbconn.DbServerConfig, user dbconn.DbUserName, pass string) string                // building the connection string for a given DB config and user/pass
	Open(dbConfig *dbconn.DbServerConfig, user dbconn.DbUserName, password dbconn.PasswordFunc) (*sql.DB, error) // opening a DB handle, asking for the user's password each time a connection is made
	SupportsReturningID() bool                                                                                   // tells whether INSERT statements can use a 'RETURNING' clause to get the new row's ID
	QueryPlaceholder() string                                                                                    // the placeholder syntax to use in queries for this DB type, e.g. "$" for Postgres, "?" for MySQL, etc.
	QueryPlaceholderIndexed() bool                                                                               // tells whether the query placeholders are indexed, e.g. "$1", "$2", etc. for Postgres, or just "?" for MySQL

	// DB server-related queries
	SchemaExistsQuery() string                                  // checking if a given schema exists in the DB server
	UserExistsQuery() string                                    // checking if a given user exists in the DB server
	CreateUserQuery(user dbconn.DbUserName, pass string) string // creating a user in the DB server

	// DB server-related error handling methods
	ParseDbError(err error) (DbError, string)

	// DB schema-related authorization queries
	GrantUsageCreateOnSchemaQuery(schema dbconn.DbSchemaName, user dbconn.DbUserName) string   // granting privileges to a user on a schema
	GrantUsageOnSchemaQuery(schema dbconn.DbSchemaName, user dbconn.DbUserName) string         // granting privileges to a user on a schema
	GrantAllPrivilegesOnSchemaQuery(schema dbconn.DbSchemaName, user dbconn.DbUserName) string // granting all privileges to a user on all tables in a schema
	GrantReadOnSchemaQuery(schema dbconn.DbSchemaName, user dbconn.DbUserName) string          // granting read privileges to a user on all tables in a schema

	// DB schema-related discovery queries
	TablesQuery() string                           // retrieving the existing table names in a given schema
	ColumnsQuery() string                          // retrieving columns info in a given schema
	ForeignKeysQuery(fkPrefix string) string       // retrieving foreign keys info in a given schema
	UniqueConstraintsQuery(ukPrefix string) string // retrieving unique constraints info in a given schema

	// DB table-related modification queries
	DropTableFkQuery(tableName string, fkName string) string                         // dropping the foreign keys of a given table
	AddNotNullQuery(tableName string, columnName string, columnType string) string   // adding a NOT NULL constraint to a given column of a given table
	DropNotNullQuery(tableName string, columnName string, columnType string) string  // dropping a NOT NULL constraint from a given column of a given table
	ModifyColumnQuery(tableName string, columnName string, columnType string) string // modifying a given column of a given table

	// DB column-related building methods
	SQLColumnDeclaration(property IBusinessObjectProperty) (string, string) // building the SQL column declaration for a given BO property
}

// ------------------------------------------------------------------------------------------------
// Goald databases
// ------------------------------------------------------------------------------------------------

// goald's own DB object
type DB struct {
	name   dbconn.DbSchemaName
	do     *sql.DB
	get    iDBAdapter
	is     iDBAdapter // synonym for 'get'
	schema *dbconn.DbSchemaConfig
}

func (thisDB *DB) Name() dbconn.DbSchemaName {
	return thisDB.name
}

// accessing the config
func (thisDB *DB) GetConfig() *dbconn.DbSchemaConfig {
	return thisDB.schema
}

// ------------------------------------------------------------------------------------------------
// Low level DB operations
// ------------------------------------------------------------------------------------------------

// a mask, when not nil, allows to hide some of the arguments of a query from the logs - useful for sensitive data like passwords
type mask []bool

func logSQL(logger logging.ILogger, db *DB, start time.Time, m mask, query string, args ...any) {
	if logger.IsVerbose() {
		// TODO later: plug in a mechanism of gathering analytics here

		// controlling the mask has the right size
		if m != nil && len(m) != len(args) {
			core.PanicMsg("Mask length %d does not match number of arguments %d", len(m), len(args))
		}

		// building the list of arguments to be logged, masking sensitive ones according to the mask
		var loggedArgs []any
		for i, arg := range args {
			if m != nil && i < len(m) && m[i] {
				loggedArgs = append(loggedArgs, "*****")
			} else {
				loggedArgs = append(loggedArgs, arg)
			}
		}

		// actual logging
		logger.Debug(
			core.Elude(fmt.Sprintf("Run from '%s' in %s: "+strings.Join(strings.Fields(query), " "), db.name, time.Since(start)), 500) +
				core.Elude(fmt.Sprintf(", with args: %+v", loggedArgs), 500),
		)
	}
}

// proxying this function so as to add functionality
func (thisDB *DB) query(logger logging.ILogger, tx *sql.Tx, m mask, query string, args ...any) (*sql.Rows, Error) {
	defer logSQL(logger, thisDB, time.Now(), m, query, args...)
	if tx != nil {
		rows, err := tx.Query(query, args...)
		return rows, TechErr(err)
	}
	rows, err := thisDB.do.Query(query, args...)
	return rows, TechErr(err)
}

// proxying this function so as to add functionality
func (thisDB *DB) exec(logger logging.ILogger, tx *sql.Tx, m mask, query string, args ...any) (sql.Result, Error) {
	defer logSQL(logger, thisDB, time.Now(), m, query, args...)
	if tx == nil {
		return nil, TechError("No transaction provided for exec query: %s", query)
	}
	res, err := tx.Exec(query, args...)
	return res, TechErr(err)
}

// proxying this function so as to add functionality - used for the 'RETURNING id'-style insert queries
func (thisDB *DB) queryRow(logger logging.ILogger, tx *sql.Tx, m mask, query string, args ...any) *sql.Row {
	defer logSQL(logger, thisDB, time.Now(), m, query, args...)
	if tx != nil {
		return tx.QueryRow(query, args...)
	}
	return thisDB.do.QueryRow(query, args...)
}

// shortcut for executing a query and panicking if it fails
func (thisDB *DB) mustQuery(logger logging.ILogger, m mask, query string, args ...any) *sql.Rows {
	rows, err := thisDB.query(logger, nil, m, query, args...)
	core.PanicMsgIfErr(err, "Error executing SQL statement: '%s' with args: %+v", query, args)
	return rows
}

// shortcut for executing a query and panicking if it fails
func (thisDB *DB) mustExec(logger logging.ILogger, m mask, query string, args ...any) sql.Result {
	defer logSQL(logger, thisDB, time.Now(), m, query, args...)
	results, err := thisDB.do.Exec(query, args...)
	core.PanicMsgIfErr(err, "Error executing SQL statement: '%s' with args: %+v", query, args)
	return results
} ///

// ------------------------------------------------------------------------------------------------
// Opening a DB, checking it, etc.
// ------------------------------------------------------------------------------------------------

func (thisServer *server) resolveDbSchema(dbSchema *dbconn.DbSchemaConfig) {
	// associating the operational Goald DB object with its config and the right adapter
	db := GetDB(dbSchema.Name)
	db.schema = dbSchema
	db.get = getDbAdapter(dbSchema.DbServer.Type)
	db.is = db.get

	// if this DB schema is the 'main' one, associate it with the server's mainDB field
	if dbSchema.Main {
		if thisServer.mainDB == nil {
			thisServer.mainDB = db
		} else {
			core.PanicMsg("There cannot be more than one 'main' DB schema")
		}
	}

	// same for the aliases of this DB schema
	for _, alias := range dbSchema.Aliases {
		aliasDB := GetDB(alias)
		aliasDB.schema = dbSchema
		aliasDB.get = db.get
		aliasDB.is = aliasDB.get
	}
}

// ------------------------------------------------------------------------------------------------
// Opening a DB, checking it, etc.
// ------------------------------------------------------------------------------------------------

func (thisServer *server) connectDbSchema(dbSchema *dbconn.DbSchemaConfig) {
	// LFG
	start := time.Now()

	// getting the right adapter for the current DB config
	adapter := getDbAdapter(dbSchema.DbServer.Type)

	// opening the DB connection
	db, err := adapter.Open(dbSchema.DbServer, dbSchema.User, getDbPasswordFunc(dbSchema.DbServer, dbSchema.User, dbSchema.Pass))
	core.PanicMsgIfErr(err, "Error opening DB schema '%s' from DB '%s'", dbSchema.Name, dbSchema.DbServer.Database)

	// checking the connection to the DB schema
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	core.PanicMsgIfErr(db.PingContext(ctx), "Error pinging DB schema '%s' from DB '%s'", dbSchema.Name, dbSchema.DbServer.Database)

	// associating the Goald DB object with the actual DB connection
	goaldDB := GetDB(dbSchema.Name)
	goaldDB.do = db

	// doing the same for this DB aliases
	for _, alias := range dbSchema.Aliases {
		goaldDBAlias := GetDB(alias)

		// resolving this DB alias also, which could not be done earlier
		goaldDBAlias.get = adapter
		goaldDBAlias.is = goaldDBAlias.get
		goaldDBAlias.schema = dbSchema

		// an alias is just another name for the same DB schema
		goaldDBAlias.name = dbSchema.Name
		goaldDBAlias.do = db
	}

	// bit of logging
	thisServer.Info(fmt.Sprintf("Established connection to DB schema '%s' in %s", dbSchema.Name, time.Since(start)))
}

// ------------------------------------------------------------------------------------------------
// Utils
// ------------------------------------------------------------------------------------------------

func getPackageForDbServerType(databaseType dbconn.DatabaseType) string {
	switch databaseType {
	case "postgresql":
		return "pgsql"
	default:
		return ""
	}
}
