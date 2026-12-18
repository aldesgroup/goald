// Generated file, do not edit!
package model

import (
	"sync"

	g "github.com/aldesgroup/goald/v2"
)

// static, reflect-free access to the definition of the CurrentUser model
type CurrentUserModel struct {
	UserModel
}

// this is the main way to refer to the CurrentUser model in the applicative code
func CurrentUser() *CurrentUserModel {
	currentUserOnce.Do(func() {
		currentUser = NewCurrentUserModel()

		// this helps dynamically access to the CurrentUser model
		g.RegisterModel("CurrentUser", currentUser)
	})

	return currentUser
}

// internal variables
var (
	currentUser     *CurrentUserModel
	currentUserOnce sync.Once
)

// fully describing each of this model's properties & relationships
func NewCurrentUserModel() *CurrentUserModel {
	thisModel := &CurrentUserModel{UserModel: *NewUserModel()}

	return thisModel
}

// making sure the CurrentUser model exists at app startup
func init() {
	CurrentUser()
}

// accessing all the CurrentUser model's properties and relation	ships
