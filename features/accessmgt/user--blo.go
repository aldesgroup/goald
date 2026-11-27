package accessmgt

import (
	"strings"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald"
	"github.com/aldesgroup/goald/_include/accessmgt/model"
	"github.com/aldesgroup/goald/features/auth"
)

// ----------------------------------------------------------------------------
// User business object implementing the goald.IUser interface
// ----------------------------------------------------------------------------

// Type check
var _ goald.IUser = (*User)(nil)

// GetProfiles implements [goald.IUser].
func (thisUser *User) GetProfiles() []goald.IUserProfile {
	return thisUser.Profiles
}

// GetCurrentProfile implements [goald.IUser].
func (thisUser *User) GetCurrentProfile() (goald.IUserProfile, error) {
	if len(thisUser.Profiles) == 0 {
		return nil, goald.Error("No profile found or loaded for the current user")
	}
	if len(thisUser.Profiles) > 1 {
		return nil, goald.Error("Multiple profiles found for the current user")
	}
	return thisUser.Profiles[0], nil
}

func (thisUser *User) GetKind() goald.PrincipalKind {
	return goald.PrincipalKindUSER
}

func (thisUser *User) GetLabel() string {
	if thisUser.FullName == "" {
		thisUser.FullName = strings.TrimSpace(thisUser.FirstName + " " + thisUser.LastName)
	}

	return thisUser.FullName
}

// ----------------------------------------------------------------------------
// Querying & loading
// ----------------------------------------------------------------------------

var queryAuthUser = goald.Find[*User, *UserQuery]().Where(
	model.User().Realm().Equals(model.UserQuery().Realm()),
	model.User().UniqueAuthID().Equals(model.UserQuery().UniqueAuthID()),
)

// ----------------------------------------------------------------------------
// Finding or creating a principal (for now, always a user) from claims
// ----------------------------------------------------------------------------

func init() {
	goald.RegisterFindOrCreatePrincipalFunc(
		goald.PrincipalKindUSER,
		model.User().GetName(),
		func(bloCtx goald.BloContext, claims *auth.Claims) (goald.IPrincipal, error) {
			// how to find the user based on the claims
			userQuery := &UserQuery{
				Realm:        claims.Realm,
				UniqueAuthID: claims.Subject,
			}

			// how we'll load the user if found
			loading := model.User().ReadWithFirstLayer()

			// search for an existing user based on the claims
			existingUser, errDB := goald.SearchBusinessObject(bloCtx, queryAuthUser, userQuery, loading)
			if errDB != nil {
				return nil, goald.ErrorC(errDB, "Failed to search for existing user based on claims")
			}
			if existingUser != nil {
				return existingUser.(*User), nil
			}

			// getting the first name and last name from the claims
			firstName, lastName := parseForNames(claims.Email, claims.Name)

			// new active profile
			newProfile := model.User().Profiles().NewTarget().(goald.IUserProfile)

			// creating a new user if not already in the DB
			newUser := &User{
				Email:           claims.Email,
				FirstName:       firstName,
				LastName:        lastName,
				PrincipalStatus: goald.PrincipalStatusACTIVE,
				PrincipalLevel:  goald.PrincipalLevelNORMAL,
				MemberOf:        []goald.IPrincipalGroup{},
				Profiles:        []goald.IUserProfile{newProfile},
				Realm:           claims.Realm,
				UniqueAuthID:    claims.Subject,
			}

			// saving this new user, unless someone has done it concurrently
			savedUser, errCreate := goald.CreateOrGet(bloCtx, newUser, queryAuthUser, userQuery, loading)
			if errCreate != nil {
				return nil, goald.ErrorC(errCreate, "Failed to create or get a user")
			}

			return savedUser.(*User), nil
		})
}

// ----------------------------------------------------------------------------
// Overriding hooks
// ----------------------------------------------------------------------------

func (thisUser *User) CheckAndChangeAfterRead(bloCtx goald.BloContext) error {
	// we're loading the user's profile as it wants to be loaded
	profile, errProf := thisUser.GetCurrentProfile()
	if errProf != nil {
		return goald.ErrorC(errProf, "Failed to get current profile for the user")
	}
	if errRead := goald.ReadRelationships(bloCtx, profile.GetCurrentProfileLoading(), profile); errRead != nil {
		return goald.ErrorC(errRead, "Failed to read relationships for the current profile")
	}
	return nil
}

// ----------------------------------------------------------------------------
// Utils
// ----------------------------------------------------------------------------

func parseForNames(email, name string) (string, string) {
	// first, we try to work with the email to extract names
	if nameFromEmail := core.Before(email, "@"); strings.Contains(nameFromEmail, ".") {
		return capitalizeName(core.Before(nameFromEmail, ".")), capitalizeName(core.After(nameFromEmail, "."))
	}

	// else, we use the name, using the first encountered space; remember: it's only guessing for init, the user can change this herself
	return capitalizeName(core.Before(name, " ")), capitalizeName(core.After(name, " "))
}

func capitalizeName(name string) string {
	parts := []string{}
	for _, part := range strings.Split(name, "-") {
		parts = append(parts, strings.ToUpper(part[:1])+strings.ToLower(part[1:]))
	}

	return strings.Join(parts, "-")
}
