package accessmgt

import (
	g "github.com/aldesgroup/goald"
	"github.com/aldesgroup/goald/features/hstatus"
)

func init() {
	g.GetOne(handleGetCurrentUser, nil).
		Label("Get the current user").
		Description("Retrieve the user information from the currently connected user").
		InGroup(groupAUTH).
		SetCalledFromWebApp().
		SetPermitted() // Allow all authenticated users to access their current user information
}

func handleGetCurrentUser(webCtx g.WebContext) (*CurrentUser, hstatus.Code, string) {
	// since we're not dealing with a public endpoint, we expect a logged-in principal to be available,
	// but only physical users have a "current user" view (e.g. not external caller apps)
	user, isUser := webCtx.GetCurrentPrincipal().(*User)
	if !isUser {
		return nil, hstatus.Forbidden, "The current caller is not a user"
	}

	// but we'll avoid mutating the original user object directly, since it can come from the cache,
	// and any modifications would affect the cached object and other processes relying on i
	clonedUser := user.Duplicate(g.DuplicationModeDUPLICATExRELATIONSHIPS, true).(*User)

	// NOTE: below is not a good way of cloning the user object, as it only performs a shallow copy
	// clonedUser := *user

	// we can safely clean the cloned user
	return &CurrentUser{User: *g.Cleaned(clonedUser)}, hstatus.OK, ""
}
