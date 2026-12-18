package accessmgt

import (
	"fmt"

	core "github.com/aldesgroup/corego"
	g "github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/hstatus"
)

func init() {
	g.GetOne(handleGetCurrentUser, currentUserLoading).
		Label("Get the current user").
		Description("Retrieve the user information from the currently connected user").
		InGroup(groupAUTH).
		SetCalledFromWebApp().
		SetPermitted() // Allow all authenticated users to access their current user information

	g.PutOne(handleUpdateCurrentUser, g.WithOnlyFieldsOf[*CurrentUser]()).
		Label("Set the current user").
		Description("Update the user information for the currently connected user").
		InGroup(groupAUTH).
		SetCalledFromWebApp().
		SetPermitted() // Allow all authenticated users to update their current user information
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

func handleUpdateCurrentUser(webCtx g.WebContext, currentUserUpdate *CurrentUser) (*CurrentUser, hstatus.Code, string) {
	// since we're not dealing with a public endpoint, we expect a logged-in principal to be available,
	// but only physical users have a "current user" view (e.g. not external caller apps)
	actualCurrentUser, isUser := webCtx.GetCurrentPrincipal().(*User)
	if !isUser {
		return nil, hstatus.Forbidden, "The current caller is not a user"
	}

	// are we actually trying to update the current user?
	if currentUserUpdate.ID == 0 {
		return nil, hstatus.BadRequest, "Current user ID is not specified"
	}
	if currentUserUpdate.ID != actualCurrentUser.ID {
		return nil, hstatus.Forbidden, "Cannot update a different user"
	}

	// the update
	if errUpd := g.UpdateBusinessObjects(webCtx.GetBloContext(), &currentUserUpdate.User); errUpd != nil {
		return nil,
			core.IfThenElse(errUpd.IsTechnical(), hstatus.InternalServerError, hstatus.BadRequest),
			fmt.Sprintf("Failed to update current user: %s", errUpd.Error())
	}

	// the result
	return currentUserUpdate, hstatus.OK, ""
}
