package dbconn

// ------------------------------------------------------------------------------------------------
// Describing DB connections
// ------------------------------------------------------------------------------------------------

type DatabaseType string
type DbSchemaName string
type DbUserName string

type DbServerConfig struct {
	Type     DatabaseType
	Host     string
	Port     int
	Database string
	SSLMode  string // e.g. "require" for Azure, empty = pgx default (prefer)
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
