package accessmgt

import "github.com/aldesgroup/goald/v2"

// type check
var _ goald.IPrincipalGroup = (*PrincipalGroup)(nil)

// GetDescription implements [goald.IPrincipalGroup].
func (u *PrincipalGroup) GetDescription() string {
	return u.Description
}

// GetMembers implements [goald.IPrincipalGroup].
func (u *PrincipalGroup) GetMembers() []goald.IPrincipal {
	return u.Members
}

// GetName implements [goald.IPrincipalGroup].
func (u *PrincipalGroup) GetName() string {
	return u.Name
}
