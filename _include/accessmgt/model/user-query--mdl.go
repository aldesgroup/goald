// Generated file, do not edit!
package model

import (
	"sync"

	g "github.com/aldesgroup/goald/v2"
)

// static, reflect-free access to the definition of the UserQuery model
type UserQueryModel struct {
	g.SearchParamValuesModel
	realm             *g.StringField
	uniqueAuthId      *g.StringField
	firstName         *g.StringField
	lastName          *g.StringField
	creationMin       *g.DateField
	creationMax       *g.DateField
	principalLevelMin *g.EnumField
	principalStatus   *g.EnumField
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
	thisModel.firstName = g.AddStringField(thisModel, "UserQuery", "FirstName", false)
	thisModel.lastName = g.AddStringField(thisModel, "UserQuery", "LastName", false)
	thisModel.creationMin = g.AddDateField(thisModel, "UserQuery", "CreationMin", false)
	thisModel.creationMax = g.AddDateField(thisModel, "UserQuery", "CreationMax", false)
	thisModel.principalLevelMin = g.AddEnumField(thisModel, "UserQuery", "PrincipalLevelMin", false, "goald.PrincipalLevel")
	thisModel.principalStatus = g.AddEnumField(thisModel, "UserQuery", "PrincipalStatus", false, "goald.PrincipalStatus")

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

func (U *UserQueryModel) FirstName() *g.StringField {
	return U.firstName
}

func (U *UserQueryModel) LastName() *g.StringField {
	return U.lastName
}

func (U *UserQueryModel) CreationMin() *g.DateField {
	return U.creationMin
}

func (U *UserQueryModel) CreationMax() *g.DateField {
	return U.creationMax
}

func (U *UserQueryModel) PrincipalLevelMin() *g.EnumField {
	return U.principalLevelMin
}

func (U *UserQueryModel) PrincipalStatus() *g.EnumField {
	return U.principalStatus
}
