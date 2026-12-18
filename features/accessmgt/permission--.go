package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/model"
	"github.com/aldesgroup/goald/v2/features/utils"
)

type Permission struct {
	goald.BusinessObject
	Owner          goald.IPermissionOwner `json:"owner,omitempty"          io:"i*" desc:"The owner of the permission, i.e. a user or user group"`
	ResourceType   utils.ModelName        `json:"resourceType,omitempty"   io:"i*" desc:"The type of resource the permission applies to"`
	PermissionType goald.PermissionType   `json:"permissionType,omitempty" io:"i*" desc:"The type of permission granted"`
}

func init() {
	model.Permission().SetDescription("Permissions define what actions can be performed and by whom")
	model.Permission().SetInDbByName("accessmgt")
	model.Permission().Owner().SetChildToParent(model.PermissionOwner().Permissions())
	model.Permission().ResourceType().SetSize(24)

	goald.SetAutoCRUD[*Permission](goald.InGroup(groupAUTH)).SetAdminOnly()
}
