// ------------------------------------------------------------------------------------------------
// Here are the enums used for building business object models
// ------------------------------------------------------------------------------------------------
package goald

// ------------------------------------------------------------------------------------------------
// the type a business object property can have
// ------------------------------------------------------------------------------------------------

// PropertyType represents the type of a business object's property
type PropertyType int

const (
	// PropertyTypeUNKNOWN : when the property type is not recognized
	PropertyTypeUNKNOWN PropertyType = iota - 1

	// PropertyTypeBOOL : for boolean properties
	PropertyTypeBOOL

	// PropertyTypeSTRING : for string properties
	PropertyTypeSTRING

	// PropertyTypeINT : for integer properties
	PropertyTypeINT

	// PropertyTypeINT64 : for integer properties
	PropertyTypeINT64

	// PropertyTypeREAL32 : for 32-bits real number properties
	PropertyTypeREAL32

	// PropertyTypeREAL64 : for 64-bits real number properties
	PropertyTypeREAL64

	// PropertyTypeDATE : for date properties
	PropertyTypeDATE

	// PropertyTypeENUM : for enum properties
	PropertyTypeENUM

	// PropertyTypeRELATIONSHIP : for relationships to other entities
	PropertyTypeRELATIONSHIP
)

var propertyTypes = map[int]string{
	int(PropertyTypeBOOL):         "boolean",
	int(PropertyTypeDATE):         "date",
	int(PropertyTypeUNKNOWN):      "unknown",
	int(PropertyTypeSTRING):       "string",
	int(PropertyTypeINT):          "integer",
	int(PropertyTypeREAL32):       "real number",
	int(PropertyTypeREAL64):       "real number (double precision)",
	int(PropertyTypeENUM):         "enum",
	int(PropertyTypeRELATIONSHIP): "relationship",
}

func (thisProperty PropertyType) String() string {
	return propertyTypes[int(thisProperty)]
}

// Val helps implement the IEnum interface
func (thisProperty PropertyType) Val() int {
	return int(thisProperty)
}

// Values helps implement the IEnum interface
func (thisProperty PropertyType) Values() map[int]string {
	return propertyTypes
}

//------------------------------------------------------------------------------
// Business object status
//------------------------------------------------------------------------------

// BoStatus defines a status for every entity: created, modified, deleted, etc...
type BoStatus int

const (
	// BoStatusUNKNOWN : entities with this status have an unknown state
	BoStatusUNKNOWN BoStatus = 0

	// BoStatusDELETED : entities with this status should not be used; they should be physically removed after a while
	BoStatusDELETED BoStatus = -1

	// BoStatusCREATED : entities with this status have just been created
	BoStatusCREATED BoStatus = 1

	// BoStatusUPDATED : entities with this status have been modified only once.
	// An entity status > 0 tells how many times an entity has been updated
	BoStatusUPDATED BoStatus = 2
)

var BoStatuses = map[int]string{
	int(BoStatusUNKNOWN): "unknown",
	int(BoStatusDELETED): "deleted",
	int(BoStatusCREATED): "created",
	int(BoStatusUPDATED): "updated",
}

func (thisStatus BoStatus) String() string {
	return BoStatuses[int(thisStatus)]
}

// Val helps implement the IEnum interface
func (thisStatus BoStatus) Val() int {
	return int(thisStatus)
}

// Values helps implement the IEnum interface
func (thisStatus BoStatus) Values() map[int]string {
	return BoStatuses
}
