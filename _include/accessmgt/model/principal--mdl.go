// Generated file, do not edit!
package model

import (
	"sync"

	g "github.com/aldesgroup/goald/v2"
)

// static, reflect-free access to the definition of the Principal model
type PrincipalModel struct {
	PermissionOwnerModel
	principalStatus *g.EnumField
	principalLevel  *g.EnumField
	realm           *g.StringField
	uniqueAuthId    *g.StringField
	memberOf        *g.Relationship
}

// this is the main way to refer to the Principal model in the applicative code
func Principal() *PrincipalModel {
	principalOnce.Do(func() {
		principal = NewPrincipalModel()

		// this helps dynamically access to the Principal model
		g.RegisterModel("Principal", principal)
	})

	return principal
}

// internal variables
var (
	principal     *PrincipalModel
	principalOnce sync.Once
)

// fully describing each of this model's properties & relationships
func NewPrincipalModel() *PrincipalModel {
	thisModel := &PrincipalModel{PermissionOwnerModel: *NewPermissionOwnerModel()}
	thisModel.principalStatus = g.AddEnumField(thisModel, "Principal", "PrincipalStatus", false, "goald.PrincipalStatus")
	thisModel.principalLevel = g.AddEnumField(thisModel, "Principal", "PrincipalLevel", false, "goald.PrincipalLevel")
	thisModel.realm = g.AddStringField(thisModel, "Principal", "Realm", false)
	thisModel.uniqueAuthId = g.AddStringField(thisModel, "Principal", "UniqueAuthID", false)
	thisModel.memberOf = g.AddPolyRelationship(thisModel, "Principal", "MemberOf", true)

	return thisModel
}

// making sure the Principal model exists at app startup
func init() {
	Principal()
}

// accessing all the Principal model's properties and relation	ships

func (P *PrincipalModel) PrincipalStatus() *g.EnumField {
	return P.principalStatus
}

func (P *PrincipalModel) PrincipalLevel() *g.EnumField {
	return P.principalLevel
}

func (P *PrincipalModel) Realm() *g.StringField {
	return P.realm
}

func (P *PrincipalModel) UniqueAuthID() *g.StringField {
	return P.uniqueAuthId
}

func (P *PrincipalModel) MemberOf() *g.Relationship {
	return P.memberOf
}
