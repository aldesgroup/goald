package accessmgt

import (
	"time"

	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/model"
	"github.com/aldesgroup/goald/v2/features/auth"
)

type UserQuery struct {
	goald.SearchParamValues
	Realm             auth.Realm            `json:"realm,omitempty"             io:"in" desc:"the realm to search a user with"`
	UniqueAuthID      string                `json:"uniqueAuthId,omitempty"      io:"in" desc:"the external ID of the user to search for"`
	FirstName         string                `json:"firstName,omitempty"         io:"in" desc:"the first name of the users to search for"`
	LastName          string                `json:"lastName,omitempty"          io:"in" desc:"the last name of the users to search for"`
	CreationMin       *time.Time            `json:"creationMin,omitempty"       io:"in" desc:"the earliest creation date of the users to search for"`
	CreationMax       *time.Time            `json:"creationMax,omitempty"       io:"in" desc:"the latest creation date of the users to search for"`
	PrincipalLevelMin goald.PrincipalLevel  `json:"principalLevelMin,omitempty" io:"in" desc:"the minimum principal level of the users to search for"`
	PrincipalStatus   goald.PrincipalStatus `json:"principalStatus,omitempty"   io:"in" desc:"the principal status of the users to search for"`
}

func init() {
	model.UserQuery().SetNotPersisted()
	model.UserQuery().SetDescription("Allows to find Users, given e.g. their realm and external ID, their names, creation dates, level or status")
}
