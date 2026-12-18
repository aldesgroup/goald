package accessmgt

import (
	"strings"
	"sync"

	core "github.com/aldesgroup/corego"
	g "github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/model"
	"github.com/aldesgroup/goald/v2/features/auth"
)

// ----------------------------------------------------------------------------
// User business object implementing the g.IUser interface
// ----------------------------------------------------------------------------

// Type check
var _ g.IUser = (*User)(nil)

// GetProfiles implements [g.IUser].
func (thisUser *User) GetProfiles() []g.IUserProfile {
	return thisUser.Profiles
}

// GetCurrentProfile implements [g.IUser].
func (thisUser *User) GetCurrentProfile() (g.IUserProfile, g.Error) {
	if len(thisUser.Profiles) == 0 {
		return nil, g.TechError("No profile found or loaded for the current user")
	}
	if len(thisUser.Profiles) > 1 {
		return nil, g.TechError("Multiple profiles found for the current user")
	}
	return thisUser.Profiles[0], nil
}

func (thisUser *User) GetKind() g.PrincipalKind {
	return g.PrincipalKindUSER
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

func currentUserLoading() g.ILoadingConfig {
	loading := []g.ILoadingConfig{
		g.With(model.User().MemberOf()),
		g.With(model.User().Permissions()),
	}

	// Goald alone provides no concrete user profile: it's up to the apps built on it. So the profile is only
	// loaded when an app has implemented it
	if userProfile, hasProfile := model.User().Profiles().NewTargetIfAny(); hasProfile {
		loading = append(loading, g.With(model.User().Profiles(),
			userProfile.(g.IUserProfile).GetCurrentProfileLoading(),
		))
	}

	return g.Load(model.User(), loading...)
}

// The loading config used when resolving the caller's user from the claims. It does not depend on the endpoint being called,
// and it can only be built once the models are resolved, hence the lazy, thread-safe, one-time initialization.
// It's a different tree from the one used by the current user endpoints, so no sub-config is shared between the two.
var principalLoading = sync.OnceValue(currentUserLoading)

var queryAuthUser = g.Find[*User, *UserQuery]().Where(
	model.User().Realm().Equals(model.UserQuery().Realm()),
	model.User().UniqueAuthID().Equals(model.UserQuery().UniqueAuthID()),
	model.User().FirstName().Equals(model.UserQuery().FirstName()),
	model.User().LastName().Equals(model.UserQuery().LastName()),
	model.User().Creation().GreaterThanOrEqual(model.UserQuery().CreationMin()),
	model.User().Creation().LessThanOrEqual(model.UserQuery().CreationMax()),
	model.User().PrincipalLevel().GreaterThanOrEqual(model.UserQuery().PrincipalLevelMin()),
	model.User().PrincipalStatus().Equals(model.UserQuery().PrincipalStatus()),
)

// ----------------------------------------------------------------------------
// Finding or creating a principal (for now, always a user) from claims
// ----------------------------------------------------------------------------

func init() {
	g.RegisterFindOrCreatePrincipalFunc(
		g.PrincipalKindUSER,
		model.User().GetName(),
		func(bloCtx g.BloContext, claims *auth.Claims, admin []string) (g.IPrincipal, g.Error) {
			// how to find the user based on the claims
			userQuery := &UserQuery{
				Realm:        claims.Realm,
				UniqueAuthID: claims.Subject,
			}

			// search for an existing user based on the claims
			existingUser, errDB := g.SearchBusinessObject(bloCtx, queryAuthUser, userQuery, principalLoading())
			if errDB != nil {
				return nil, g.NewErrorC(errDB, "Failed to search for existing user based on claims")
			}
			if existingUser != nil {
				return existingUser.(*User), nil
			}

			// getting the first name and last name from the claims
			firstName, lastName := parseForNames(claims.Email, claims.Name)

			// new active profile
			newProfile := model.User().Profiles().NewTarget().(g.IUserProfile)

			// the user level
			userEmail := strings.ToLower(claims.Email)
			userLevel := g.PrincipalLevelNORMAL
			if core.InSlice(admin, userEmail) {
				userLevel = g.PrincipalLevelADMIN
			}

			// creating a new user if not already in the DB
			newUser := &User{
				Email:           userEmail,
				FirstName:       firstName,
				LastName:        lastName,
				PrincipalStatus: g.PrincipalStatusACTIVE,
				PrincipalLevel:  userLevel,
				MemberOf:        []g.IPrincipalGroup{},
				Profiles:        []g.IUserProfile{newProfile},
				Realm:           claims.Realm,
				UniqueAuthID:    claims.Subject,
			}

			// saving this new user, unless someone has done it concurrently
			savedUser, errCreate := g.CreateOrGet(bloCtx, newUser, queryAuthUser, userQuery, principalLoading())
			if errCreate != nil {
				return nil, g.NewErrorC(errCreate, "Failed to create or get a user")
			}

			return savedUser.(*User), nil
		})
}

// ----------------------------------------------------------------------------
// Overriding hooks
// ----------------------------------------------------------------------------

func (thisUser *User) CheckAndChangeBeforeInsert(bloCtx g.BloContext) g.Error {
	// for now, users can only be self-created
	if principal := bloCtx.GetCurrentPrincipal(); principal != nil {
		return g.FuncError("Cannot insert user when a principal is already present in the context")
	}

	return nil
}

func (thisUser *User) CheckAndChangeAfterRead(bloCtx g.BloContext) g.Error {
	// nothing for now
	return nil
}

func (thisUser *User) CheckAndChangeBeforeUpdate(bloCtx g.BloContext, instore g.IBusinessObject) g.Error {
	// always call the super method first
	if err := thisUser.Principal.CheckAndChangeBeforeUpdate(bloCtx, instore); err != nil {
		return err
	}

	// retrieving the instore user
	instoreUser := instore.(*User)

	// a bit of normalization
	thisUser.Email = strings.ToLower(thisUser.Email)

	// some checks
	if thisUser.Email != instoreUser.Email {
		return g.FuncError("Email cannot be changed for the user (for now)")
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
