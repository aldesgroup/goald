// Generated file, do not edit!
package model

import (
	"sync"

	g "github.com/aldesgroup/goald/v2"
)

// static, reflect-free access to the definition of the PrincipalGroup model
type PrincipalGroupModel struct {
	PermissionOwnerModel
	name        *g.StringField
	description *g.StringField
	members     *g.Relationship
}

// this is the main way to refer to the PrincipalGroup model in the applicative code
func PrincipalGroup() *PrincipalGroupModel {
	principalGroupOnce.Do(func() {
		principalGroup = NewPrincipalGroupModel()

		// this helps dynamically access to the PrincipalGroup model
		g.RegisterModel("PrincipalGroup", principalGroup)
	})

	return principalGroup
}

// internal variables
var (
	principalGroup     *PrincipalGroupModel
	principalGroupOnce sync.Once
)

// fully describing each of this model's properties & relationships
func NewPrincipalGroupModel() *PrincipalGroupModel {
	thisModel := &PrincipalGroupModel{PermissionOwnerModel: *NewPermissionOwnerModel()}
	thisModel.name = g.AddStringField(thisModel, "PrincipalGroup", "Name", false)
	thisModel.description = g.AddStringField(thisModel, "PrincipalGroup", "Description", false)
	thisModel.members = g.AddPolyRelationship(thisModel, "PrincipalGroup", "Members", true)

	return thisModel
}

// making sure the PrincipalGroup model exists at app startup
func init() {
	PrincipalGroup()
}

// accessing all the PrincipalGroup model's properties and relation	ships

func (P *PrincipalGroupModel) Name() *g.StringField {
	return P.name
}

func (P *PrincipalGroupModel) Description() *g.StringField {
	return P.description
}

func (P *PrincipalGroupModel) Members() *g.Relationship {
	return P.members
}
