package accessmgt

import (
	"github.com/aldesgroup/goald"
	"github.com/aldesgroup/goald/features/auth"
)

// ----------------------------------------------------------------------------
// Principal business object implementing the goald.IPrincipal interface
// ----------------------------------------------------------------------------

// type check
var _ goald.IPrincipal = (*Principal)(nil)

func (thisPrincipal *Principal) GetKind() goald.PrincipalKind {
	panic("To implement in a concrete type")
}

func (thisPrincipal *Principal) GetPrincipalStatus() goald.PrincipalStatus {
	return thisPrincipal.PrincipalStatus
}

func (thisPrincipal *Principal) GetPrincipalLevel() goald.PrincipalLevel {
	return thisPrincipal.PrincipalLevel
}

func (thisPrincipal *Principal) GetRealm() auth.Realm {
	return thisPrincipal.Realm
}

func (thisPrincipal *Principal) GetUniqueAuthID() string {
	return thisPrincipal.UniqueAuthID
}

func (thisPrincipal *Principal) GetLabel() string {
	panic("To implement in a concrete type")
}

func (thisPrincipal *Principal) GetMemberships() []goald.IPrincipalGroup {
	return thisPrincipal.MemberOf
}
