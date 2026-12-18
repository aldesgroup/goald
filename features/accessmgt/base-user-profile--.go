package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/model"
)

type BaseUserProfile struct {
	goald.BusinessObject
	User          *User                 `json:"user,omitempty"          io:"in" desc:"The user associated with the profile"`
	ProfileStatus goald.PrincipalStatus `json:"profileStatus,omitempty" io:"in" desc:"The status of the user profile"`
}

func init() {
	model.BaseUserProfile().SetAbstract()
	model.BaseUserProfile().User().SetChildToParent(model.User().Profiles())
}
