// Package azure provides a goald.IDbCredentialProvider relying on the Azure identity of the running app, for the DB
// servers hosted by Azure Database for PostgreSQL where password authentication is turned off.
//
// With this provider (auth: az_managed_identity), a DB "user" is a role bound to a Microsoft Entra ID principal; the app
// connects with the name of that role as the user, and with an Entra access token as the password. The principal can be
// a group the app's identity belongs to, which allows several apps to share the same role (e.g. for a shared schema).
//
// The identity is the one the Azure SDK finds: the user-assigned managed identity designated by AZURE_CLIENT_ID
// when running in Azure, or the developer's 'az login' session when running anywhere else.
package azure

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/dbconn"
)

// the value to put in the "auth" setting of a DB server's config
const AuthTypeAZxMANAGEDxIDENTITY dbconn.AuthType = "az_managed_identity"

// the scope of the tokens accepted by Azure Database for PostgreSQL
const tokenScope = "https://ossrdbms-aad.database.windows.net/.default"

// the database in which the Entra-related functions are available
const usersDatabase = "postgres"

type credentialProvider struct {
	credential     *azidentity.DefaultAzureCredential
	credentialErr  error
	credentialOnce sync.Once
}

func init() {
	goald.RegisterDbCredentialProvider(&credentialProvider{})
}

// AuthType implements [goald.IDbCredentialProvider].
func (thisProvider *credentialProvider) AuthType() dbconn.AuthType {
	return AuthTypeAZxMANAGEDxIDENTITY
}

// Password implements [goald.IDbCredentialProvider]; the credential keeps the tokens until they're close to their expiry
func (thisProvider *credentialProvider) Password(ctx context.Context, _ *dbconn.DbServerConfig, _ dbconn.DbUserName) (string, error) {
	thisProvider.credentialOnce.Do(func() {
		thisProvider.credential, thisProvider.credentialErr = azidentity.NewDefaultAzureCredential(nil)
	})
	if thisProvider.credentialErr != nil {
		return "", fmt.Errorf("no Azure credential available: %w", thisProvider.credentialErr)
	}

	token, errToken := thisProvider.credential.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{tokenScope}})
	if errToken != nil {
		return "", fmt.Errorf("could not get an Azure token for the DB: %w", errToken)
	}

	return token.Token, nil
}

// UserCreationStatements implements [goald.IDbCredentialProvider].
func (thisProvider *credentialProvider) UserCreationStatements(server *dbconn.DbServerConfig, user dbconn.DbUserName) ([]dbconn.AdminStatement, error) {
	if err := checkDbType(server); err != nil {
		return nil, err
	}

	// the name of the user must be the display name of the Entra principal
	return []dbconn.AdminStatement{{
		Database: usersDatabase,
		SQL:      fmt.Sprintf("SELECT pgaadauth_create_principal('%s', false, false)", strings.ReplaceAll(string(user), "'", "''")),
	}}, nil
}

// FinalizationStatements implements [goald.IDbCredentialProvider]. Users being server-wide, and everybody being allowed to connect to
// any database by default, the identities of an environment could otherwise at least connect to the database of another environment
func (thisProvider *credentialProvider) FinalizationStatements(server *dbconn.DbServerConfig) ([]dbconn.AdminStatement, error) {
	if err := checkDbType(server); err != nil {
		return nil, err
	}

	// the users that must remain able to connect
	users := map[dbconn.DbUserName]bool{server.Admin.User: true}
	for _, schema := range server.Schemas {
		users[schema.User] = true
	}
	sortedUsers := make([]string, 0, len(users))
	for user := range users {
		sortedUsers = append(sortedUsers, string(user))
	}
	sort.Strings(sortedUsers)

	// granting first, to not lock anybody out, and only then revoking
	database := quoteIdentifier(server.Database)
	statements := make([]dbconn.AdminStatement, 0, len(sortedUsers)+1)
	for _, user := range sortedUsers {
		statements = append(statements, dbconn.AdminStatement{
			SQL: fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s", database, quoteIdentifier(user)),
		})
	}

	return append(statements, dbconn.AdminStatement{
		SQL: fmt.Sprintf("REVOKE CONNECT ON DATABASE %s FROM PUBLIC", database),
	}), nil
}

// ------------------------------------------------------------------------------------------------
// Utils
// ------------------------------------------------------------------------------------------------

func checkDbType(server *dbconn.DbServerConfig) error {
	if server.Type != goald.DbTypePOSTGRESQL {
		return fmt.Errorf("the '%s' auth type does not support '%s' DB servers", AuthTypeAZxMANAGEDxIDENTITY, server.Type)
	}

	return nil
}

func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
