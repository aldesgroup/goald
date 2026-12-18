package goald

import (
	"context"
	"sync"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/dbconn"
)

// ------------------------------------------------------------------------------------------------
// DB credential providers
//
// A DB credential provider gets the password Goald needs to connect to a DB server, when it can't just be
// written in the config - e.g. a short-lived token delivered by the platform's identity service. It's
// selected by the "auth" value of a DB server's config, which Goald doesn't interpret: it's the provider's
// own AuthType. A server without any "auth" simply uses the configured user / password.
//
// This is independent from the DB adapters, which know how to talk to a type of DB, and from the auth
// providers, which validate the tokens presented by the callers of the API.
// ------------------------------------------------------------------------------------------------

type IDbCredentialProvider interface {
	// AuthType identifies this implementation; must match the "auth" configured for a DB server.
	AuthType() dbconn.AuthType

	// Password returns the password to connect to the DB server as the given user. It's called each time a new
	// connection is opened, so the implementation is expected to cache what's expensive to get.
	Password(ctx context.Context, server *dbconn.DbServerConfig, user dbconn.DbUserName) (string, error)

	// UserCreationStatements returns the statements the DB server's admin has to run to create the given user,
	// in such a way that this provider can then authenticate it. An error means this provider can't deal with this
	// type of DB server.
	UserCreationStatements(server *dbconn.DbServerConfig, user dbconn.DbUserName) ([]dbconn.AdminStatement, error)

	// FinalizationStatements returns the statements the DB server's admin has to run once all the users and
	// schemas of the server have been created, e.g. to restrict who can connect to the database.
	FinalizationStatements(server *dbconn.DbServerConfig) ([]dbconn.AdminStatement, error)
}

// ------------------------------------------------------------------------------------------------
// Registering the available credential providers, by auth type
// ------------------------------------------------------------------------------------------------

var dbCredentialProviderRegistry = &struct {
	items map[dbconn.AuthType]IDbCredentialProvider
	mx    sync.Mutex
}{items: map[dbconn.AuthType]IDbCredentialProvider{}}

// RegisterDbCredentialProvider makes a DB credential provider available under its own AuthType - typically called
// from such an implementation's package init(). Panics if a provider is already registered for that type.
func RegisterDbCredentialProvider(provider IDbCredentialProvider) IDbCredentialProvider {
	dbCredentialProviderRegistry.mx.Lock()
	defer dbCredentialProviderRegistry.mx.Unlock()

	core.PanicMsgIf(dbCredentialProviderRegistry.items[provider.AuthType()] != nil,
		"There's already a DB credential provider registered for auth type '%s'", provider.AuthType())

	dbCredentialProviderRegistry.items[provider.AuthType()] = provider

	return provider
}

// getDbCredentialProvider returns the provider configured for a DB server, or nil if the server has none
func getDbCredentialProvider(dbConfig *dbconn.DbServerConfig) IDbCredentialProvider {
	if dbConfig.Auth == "" {
		return nil
	}

	dbCredentialProviderRegistry.mx.Lock()
	defer dbCredentialProviderRegistry.mx.Unlock()

	provider := dbCredentialProviderRegistry.items[dbConfig.Auth]
	core.PanicMsgIf(provider == nil,
		"No DB credential provider found for auth type '%s'; the package of the provider should be imported", dbConfig.Auth)

	return provider
}

// getDbPasswordFunc returns how to get the password to connect to a DB server as the given user: from the
// server's credential provider if it has one, otherwise as it is written in the config
func getDbPasswordFunc(dbConfig *dbconn.DbServerConfig, user dbconn.DbUserName, configuredPass string) dbconn.PasswordFunc {
	if provider := getDbCredentialProvider(dbConfig); provider != nil {
		return func(ctx context.Context) (string, error) {
			return provider.Password(ctx, dbConfig, user)
		}
	}

	return func(context.Context) (string, error) {
		return configuredPass, nil
	}
}
