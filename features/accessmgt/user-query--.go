package accessmgt

import (
	"github.com/aldesgroup/goald"
	"github.com/aldesgroup/goald/_include/accessmgt/model"
	"github.com/aldesgroup/goald/features/auth"
)

type UserQuery struct {
	goald.SearchParamValues
	Realm        auth.Realm `json:"realm,omitempty"        io:"i*" desc:"the realm to search a user with"`
	UniqueAuthID string     `json:"uniqueAuthId,omitempty" io:"i*" desc:"the external ID of the user to search for"`
}

func init() {
	model.UserQuery().SetNotPersisted()
	model.UserQuery().SetDescription("Allows to find a User, given her/his realm and external ID")
}
