// Generated file, do not edit!
package model

import (
	"sync"

	g "github.com/aldesgroup/goald/v2"
)

// static, reflect-free access to the definition of the User model
type UserModel struct {
	PrincipalModel
	email     *g.StringField
	firstName *g.StringField
	lastName  *g.StringField
	profiles  *g.Relationship
	fullName  *g.StringField
}

// this is the main way to refer to the User model in the applicative code
func User() *UserModel {
	userOnce.Do(func() {
		user = NewUserModel()

		// this helps dynamically access to the User model
		g.RegisterModel("User", user)
	})

	return user
}

// internal variables
var (
	user     *UserModel
	userOnce sync.Once
)

// fully describing each of this model's properties & relationships
func NewUserModel() *UserModel {
	thisModel := &UserModel{PrincipalModel: *NewPrincipalModel()}
	thisModel.email = g.AddStringField(thisModel, "User", "Email", false)
	thisModel.firstName = g.AddStringField(thisModel, "User", "FirstName", false)
	thisModel.lastName = g.AddStringField(thisModel, "User", "LastName", false)
	thisModel.profiles = g.AddPolyRelationship(thisModel, "User", "Profiles", true)
	thisModel.fullName = g.AddStringField(thisModel, "User", "FullName", false)

	return thisModel
}

// making sure the User model exists at app startup
func init() {
	User()
}

// accessing all the User model's properties and relation	ships

func (U *UserModel) Email() *g.StringField {
	return U.email
}

func (U *UserModel) FirstName() *g.StringField {
	return U.firstName
}

func (U *UserModel) LastName() *g.StringField {
	return U.lastName
}

func (U *UserModel) Profiles() *g.Relationship {
	return U.profiles
}

func (U *UserModel) FullName() *g.StringField {
	return U.fullName
}
