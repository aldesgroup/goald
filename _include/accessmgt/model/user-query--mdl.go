// Generated file, do not edit!
package model

import (
	"sync"

	g "github.com/aldesgroup/goald"
)

// static, reflect-free access to the definition of the UserQuery model
type UserQueryModel struct {
	g.SearchParamValuesModel
	realm        *g.StringField
	uniqueAuthId *g.StringField
}

// this is the main way to refer to the UserQuery model in the applicative code
func UserQuery() *UserQueryModel {
	userQueryOnce.Do(func() {
		userQuery = NewUserQueryModel()

		// this helps dynamically access to the UserQuery model
		g.RegisterModel("UserQuery", userQuery)
	})

	return userQuery
}

// internal variables
var (
	userQuery     *UserQueryModel
	userQueryOnce sync.Once
)

// fully describing each of this model's properties & relationships
func NewUserQueryModel() *UserQueryModel {
	thisModel := &UserQueryModel{SearchParamValuesModel: *g.NewSearchParamValuesModel()}
	thisModel.realm = g.AddStringField(thisModel, "UserQuery", "Realm", false)
	thisModel.uniqueAuthId = g.AddStringField(thisModel, "UserQuery", "UniqueAuthID", false)

	return thisModel
}

// making sure the UserQuery model exists at app startup
func init() {
	UserQuery()
}

// accessing all the UserQuery model's properties and relation	ships

func (U *UserQueryModel) Realm() *g.StringField {
	return U.realm
}

func (U *UserQueryModel) UniqueAuthID() *g.StringField {
	return U.uniqueAuthId
}
