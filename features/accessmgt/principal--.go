package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/model"
	"github.com/aldesgroup/goald/v2/features/auth"
	"github.com/aldesgroup/goald/v2/features/utils"
)

type Principal struct {
	PermissionOwner
	PrincipalStatus goald.PrincipalStatus   `json:"principalStatus,omitempty" io:"o*" desc:"the status of the principal"`
	PrincipalLevel  goald.PrincipalLevel    `json:"principalLevel,omitempty"  io:"in" desc:"the level of the principal"`
	Realm           auth.Realm              `json:"realm,omitempty"           io:"i*" desc:"the realm to which this %s belongs"`
	UniqueAuthID    string                  `json:"uniqueAuthId,omitempty"    io:"i*" desc:"the unique identifier ('oid' claim) of this %s in its external identity provider, if any"`
	MemberOf        []goald.IPrincipalGroup `json:"memberOf,omitempty"        io:"in" desc:"the list of principal groups the %s is a member of"`

	// technical properties
	allPermissions map[utils.ModelName]goald.IPermission
}

func init() {
	model.Principal().SetAbstract()
	model.Principal().Realm().SetSize(24)
	model.Principal().UniqueAuthID().SetSize(64)
	model.Principal().UniqueAuthID().SetUnique()
	model.Principal().MemberOf().SetSourceToTarget(model.PrincipalGroup().Members())
}
