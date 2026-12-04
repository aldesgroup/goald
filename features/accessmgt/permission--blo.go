package accessmgt

import (
	"github.com/aldesgroup/goald"
	"github.com/aldesgroup/goald/features/utils"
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
