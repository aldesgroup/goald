package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ----------------------------------------------------------------------------
// Implementing IPermission
// ----------------------------------------------------------------------------

// type check
var _ goald.IPermission = (*Permission)(nil)

func (thisPermission *Permission) GetOwner() goald.IPermissionOwner {
	return thisPermission.Owner
}

func (thisPermission *Permission) GetResourceType() utils.ModelName {
	return thisPermission.ResourceType
}

func (thisPermission *Permission) GetType() goald.PermissionType {
	return thisPermission.PermissionType
}
