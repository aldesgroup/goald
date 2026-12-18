// Generated file, do not edit!
package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	g "github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/model"
)

type PrincipalGroup struct {
	PermissionOwner
	Name        string             `json:"name,omitempty"        io:"i*" desc:"the principal group's name"`
	Description string             `json:"description,omitempty" io:"in" desc:"the principal group's description"`
	Members     []goald.IPrincipal `json:"members,omitempty"     io:"in" desc:"the principal group's members"`
}

func init() {
	model.PrincipalGroup().SetDescription("Principal groups are used to group principals together, for example to assign them the same permissions")
	model.PrincipalGroup().SetInDbByName("accessmgt") // you have to have an 'accessmgt' database to use this feature, or at least alias your database as 'accessmgt' in the config file
	model.PrincipalGroup().Name().SetSize(24).SetUnique()
	model.PrincipalGroup().Description().SetSize(64)

	goald.SetAutoCRUD[*PrincipalGroup](g.InGroup(groupAUTH).ListBObjsWith(g.WithFirstLayerOf[*PrincipalGroup]()))
}
