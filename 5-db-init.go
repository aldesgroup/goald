package goald

import (
	"fmt"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/dbconn"
)

func (thisServer *server) initDbServer(dbConfig *dbconn.DbServerConfig) {
	// getting the DB adapter for this DB type
	adapter := getDbAdapter(dbConfig.Type)

	// the credential provider for this server, if any
	credentialProvider := getDbCredentialProvider(dbConfig)

	// opening the DB connection
	db, err := adapter.Open(dbConfig, dbConfig.Admin.User, getDbPasswordFunc(dbConfig, dbConfig.Admin.User, dbConfig.Admin.Pass))
	core.PanicMsgIfErr(err, "Error opening DB connection")

	// testing the DB connection - retrying this 10 times with a 1 second delay between each retry
	core.PanicMsgIfErr(db.Ping(), "Error pinging DB")
	thisServer.Info("Successfully connected to " + string(dbConfig.Type) + " DB server: " + dbConfig.Database)

	// the function we'll use to execute SQL statements
	execSQL := func(sqlStmt string, args ...any) {
		query := fmt.Sprintf(sqlStmt, args...)
		_, err := db.Exec(fmt.Sprintf(sqlStmt, args...))
		core.PanicMsgIfErr(err, "Error executing SQL statement: '%s'", query)
		thisServer.Debug("Successfully run: " + query)
	}

	// the function we'll use to execute the statements provided by the credential provider, which may have to be run in another database
	execAdminStatements := func(statements []dbconn.AdminStatement) {
		for _, statement := range statements {
			func() {
				target := db
				if statement.Database != "" && statement.Database != dbConfig.Database {
					otherDbConfig := *dbConfig
					otherDbConfig.Database = statement.Database
					var errOpen error
					target, errOpen = adapter.Open(&otherDbConfig, dbConfig.Admin.User, getDbPasswordFunc(&otherDbConfig, dbConfig.Admin.User, dbConfig.Admin.Pass))
					core.PanicMsgIfErr(errOpen, "Error opening DB connection to '%s'", statement.Database)
					defer target.Close()
				}

				_, errExec := target.Exec(statement.SQL)
				core.PanicMsgIfErr(errExec, "Error executing SQL statement: '%s'", statement.SQL)
				thisServer.Debug("Successfully run: " + statement.SQL)
			}()
		}
	}

	// creating the schemas and users for each schema defined in the config
	for _, schema := range dbConfig.Schemas {
		// creating the schema only if it doesn't exist yet
		var schemaExists bool
		err = db.QueryRow(adapter.SchemaExistsQuery(), schema.Name).Scan(&schemaExists)
		core.PanicMsgIfErr(err, "Error checking if schema '%s' exists", schema.Name)
		if !schemaExists {
			execSQL("CREATE SCHEMA \"%s\"", schema.Name)
		}

		// creating the user for the schema only if it doesn't exist yet
		var userExists bool
		err = db.QueryRow(adapter.UserExistsQuery(), schema.User).Scan(&userExists)
		core.PanicMsgIfErr(err, "Error checking if user '%s' exists", schema.User)
		if !userExists {
			// creating the user for the schema
			if credentialProvider != nil {
				statements, errStatements := credentialProvider.UserCreationStatements(dbConfig, schema.User)
				core.PanicMsgIfErr(errStatements, "Error getting the statements creating user '%s'", schema.User)
				execAdminStatements(statements)
			} else {
				execSQL("%s", adapter.CreateUserQuery(schema.User, schema.Pass))
			}

			// granting privileges to the user on the schema
			execSQL("%s", adapter.GrantUsageCreateOnSchemaQuery(schema.Name, schema.User))
		}
	}

	// granting access between schemas if specified
	for _, schema := range dbConfig.Schemas {
		for otherUser := range schema.Access {
			// granting privileges to the user on the other schema
			execSQL("%s", adapter.GrantUsageOnSchemaQuery(schema.Name, otherUser))
		}
	}

	// the final touch, if the credential provider has one
	if credentialProvider != nil {
		statements, errStatements := credentialProvider.FinalizationStatements(dbConfig)
		core.PanicMsgIfErr(errStatements, "Error getting the statements finalizing the DB server's initialisation")
		execAdminStatements(statements)
	}
}
