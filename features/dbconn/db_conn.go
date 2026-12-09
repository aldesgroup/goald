package dbconn

import "context"

// ------------------------------------------------------------------------------------------------
// Describing DB connections
// ------------------------------------------------------------------------------------------------

type DatabaseType string
type DbSchemaName string
type DbUserName string

// AuthType designates a credential provider (see goald.IDbCredentialProvider), which is what gets the password to
// connect to a DB server; the empty value means the user / password written in the config are used as is
type AuthType string

// PasswordFunc returns the password to use when opening a new connection; DB adapters call it each time they need
// to, so that short-lived passwords (e.g. tokens) are never stale
type PasswordFunc func(ctx context.Context) (string, error)

// AdminStatement is a statement to be run by the DB server's admin
type AdminStatement struct {
	Database string // the database to run the statement in; empty = the application's database
	SQL      string
}

type DbServerConfig struct {
	Type     DatabaseType
	Host     string
	Port     int
	Database string
	SSLMode  string   // e.g. "require" for Azure, empty = pgx default (prefer)
	Auth     AuthType // the credential provider to use; empty = no provider, the configured user / password are used
	Admin    *struct {
		User DbUserName
		Pass string
	}
	Schemas map[DbSchemaName]*DbSchemaConfig
}

type schemaAccessType string

const (
	SchemaAccessREAD  schemaAccessType = "read"
	SchemaAccessWRITE schemaAccessType = "write"
)

type DbSchemaConfig struct {
	Name    DbSchemaName
	Main    bool // indicates if this is the main schema for querying the database; only one schema should have this set to true
	User    DbUserName
	Pass    string
	Access  map[DbUserName]schemaAccessType // access to this schema for other users (user -> access type)
	Aliases []DbSchemaName                  // other names for this schema

	DbServer *DbServerConfig // back reference to the parent DB config
}
