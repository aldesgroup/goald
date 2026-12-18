// ------------------------------------------------------------------------------------------------
// Here are the enums used for authentication
// ------------------------------------------------------------------------------------------------
package goald

import "github.com/aldesgroup/goald/v2/features/utils"

// ------------------------------------------------------------------------------------------------
// the type of a permission
// ------------------------------------------------------------------------------------------------

type PermissionType int

const (
	PermissionTypeUNKNOWN PermissionType = 0
	PermissionTypeREAD    PermissionType = 1
	PermissionTypeWRITE   PermissionType = 2
	PermissionTypeDELETE  PermissionType = 3
)

var permissionTypes = map[int]string{
	int(PermissionTypeUNKNOWN): "unknown",
	int(PermissionTypeREAD):    "read",
	int(PermissionTypeWRITE):   "write",
	int(PermissionTypeDELETE):  "delete",
}

func (thisProperty PermissionType) String() string {
	return permissionTypes[int(thisProperty)]
}

// Val helps implement the IEnum interface
func (thisProperty PermissionType) Val() int {
	return int(thisProperty)
}

// Values helps implement the IEnum interface
func (thisProperty PermissionType) Values() map[int]string {
	return permissionTypes
}

// ------------------------------------------------------------------------------------------------
// the kind of a principal, i.e. of an entity that can act on the system
// ------------------------------------------------------------------------------------------------

type PrincipalKind int

const (
	PrincipalKindUNKNOWN PrincipalKind = 0
	PrincipalKindUSER    PrincipalKind = 1 // a physical user
)

var principalKinds = map[int]string{
	int(PrincipalKindUNKNOWN): "unknown",
	int(PrincipalKindUSER):    "user",
}

func (thisProperty PrincipalKind) String() string {
	return principalKinds[int(thisProperty)]
}

// Val helps implement the IEnum interface
func (thisProperty PrincipalKind) Val() int {
	return int(thisProperty)
}

// Values helps implement the IEnum interface
func (thisProperty PrincipalKind) Values() map[int]string {
	return principalKinds
}

// principalKindToModel tells which business object model implements each kind of principal
var principalKindToModel = map[PrincipalKind]utils.ModelName{}

// ------------------------------------------------------------------------------------------------
// the status of a user or a user profile
// ------------------------------------------------------------------------------------------------

type PrincipalStatus int

const (
	PrincipalStatusINACTIVE    PrincipalStatus = 0
	PrincipalStatusTOxCONFIRM  PrincipalStatus = 1
	PrincipalStatusACTIVE      PrincipalStatus = 2
	PrincipalStatusTOxVALIDATE PrincipalStatus = -1
	PrincipalStatusSUSPENDED   PrincipalStatus = -2
)

var principalStatuses = map[int]string{
	int(PrincipalStatusINACTIVE):    "inactive",
	int(PrincipalStatusTOxCONFIRM):  "to confirm",
	int(PrincipalStatusACTIVE):      "active",
	int(PrincipalStatusTOxVALIDATE): "to validate",
	int(PrincipalStatusSUSPENDED):   "suspended",
}

var principalStatusesALLOWED = []PrincipalStatus{
	PrincipalStatusACTIVE,
	PrincipalStatusTOxCONFIRM,
}

func (thisProperty PrincipalStatus) String() string {
	return principalStatuses[int(thisProperty)]
}

// Val helps implement the IEnum interface
func (thisProperty PrincipalStatus) Val() int {
	return int(thisProperty)
}

// Values helps implement the IEnum interface
func (thisProperty PrincipalStatus) Values() map[int]string {
	return principalStatuses
}

// ------------------------------------------------------------------------------------------------
// the level of a user
// ------------------------------------------------------------------------------------------------

type PrincipalLevel int

const (
	PrincipalLevelNORMAL PrincipalLevel = 1
	PrincipalLevelSUPER  PrincipalLevel = 5
	PrincipalLevelADMIN  PrincipalLevel = 9
)

var PrincipalLevels = map[int]string{
	int(PrincipalLevelNORMAL): "normal",
	int(PrincipalLevelSUPER):  "super",
	int(PrincipalLevelADMIN):  "admin",
}

func (thisProperty PrincipalLevel) String() string {
	return PrincipalLevels[int(thisProperty)]
}

// Val helps implement the IEnum interface
func (thisProperty PrincipalLevel) Val() int {
	return int(thisProperty)
}

// Values helps implement the IEnum interface
func (thisProperty PrincipalLevel) Values() map[int]string {
	return PrincipalLevels
}

func (thisProperty PrincipalLevel) IsAdmin() bool {
	return thisProperty == PrincipalLevelADMIN
}
