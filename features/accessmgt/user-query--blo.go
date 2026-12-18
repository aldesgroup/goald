package accessmgt

import g "github.com/aldesgroup/goald/v2"

func (thisUserQuery *UserQuery) DoBeforeSearch(bloCtx g.BloContext) g.Error {
	// making sure we're using the minimum principal level if not set
	if thisUserQuery.PrincipalLevelMin == 0 {
		thisUserQuery.PrincipalLevelMin = g.PrincipalLevelNORMAL
	}

	return nil
}
