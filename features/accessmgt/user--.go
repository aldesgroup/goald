// Generated file, do not edit!
package accessmgt

import (
	"github.com/aldesgroup/goald/v2"
	g "github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/model"
)

// Provides a partial implementation of the User business object
type User struct {
	Principal
	Email     string               `json:"email,omitempty"     io:"i*" desc:"the %s's email address, which serves as her/his username"`
	FirstName string               `json:"firstName,omitempty" io:"i*" desc:"the %s's first name"`
	LastName  string               `json:"lastName,omitempty"  io:"i*" desc:"the %s's last name"`
	Profiles  []goald.IUserProfile `json:"profiles,omitempty"  io:"in" desc:"the list of profiles associated with the %s"`
	FullName  string               `json:"fullName,omitempty"  io:"o*" desc:"the full name of the %s"`
}

func init() {
	model.User().SetInDbByName("accessmgt")
	model.User().SetDescription("Represents a physical user")
	model.User().FirstName().SetSize(24)
	model.User().FirstName().SetPersonal()
	model.User().LastName().SetSize(32)
	model.User().LastName().SetPersonal()
	model.User().Email().SetSize(64)
	model.User().Email().SetUnique()
	model.User().Email().SetPersonal()

	model.User().FullName().SetNotPersisted()

	// a User can be a creator of her/himself
	model.User().SetSelfCreate()

	g.SetAutoCRUDS(g.InGroup(groupAUTH), queryAuthUser).SetAdminOnly().SetCalledFromWebApp()
}
