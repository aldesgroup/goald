package accessmgt

import "github.com/aldesgroup/goald/v2/_include/accessmgt/model"

// An abstract representation of the currently connected user.
type CurrentUser struct {
	User
}

func init() {
	model.CurrentUser().SetAbstract()
}
