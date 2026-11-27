package goald

// Cleaned is a utility function that removes cycles from a business object and returns it.
func Cleaned[BOTYPE IBusinessObject](bObj BOTYPE) BOTYPE {
	bObj.RemoveCycles()
	bObj.SetModelNames()
	return bObj
}

// AllCleaned is a utility function that removes cycles from a slice of business objects and returns it.
func AllCleaned[BOTYPE IBusinessObject](bObjs []BOTYPE) []BOTYPE {
	for _, bObj := range bObjs {
		bObj.RemoveCycles()
		bObj.SetModelNames()
	}
	return bObjs
}

// AllCastAndCleaned removes cycles from a slice of business objects and casts each of them to the specified type BOTYPE.
func AllCastAndCleaned[BOTYPE IBusinessObject](bObjs []IBusinessObject) []BOTYPE {
	castBObjs := make([]BOTYPE, len(bObjs))
	for i, bObj := range bObjs {
		bObj.RemoveCycles()
		bObj.SetModelNames()
		castBObjs[i] = bObj.(BOTYPE)
	}
	return castBObjs
}
