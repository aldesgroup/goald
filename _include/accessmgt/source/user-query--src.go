// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/accessmgt"
)

type UserQueryModelSource struct {
	goald.IBusinessObjectModelSource
}

func ForUserQuery(srcPath, lastMod string) goald.IBusinessObjectModelSource {
	return &UserQueryModelSource{IBusinessObjectModelSource: goald.NewBusinessObjectModelSource(srcPath, "UserQuery", lastMod)}
}

func (this *UserQueryModelSource) NewObject() any {
	return &accessmgt.UserQuery{}
}

func (this *UserQueryModelSource) NewSlice() any {
	return &[]*accessmgt.UserQuery{}
}

func (this *UserQueryModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*accessmgt.UserQuery)
	*s = append(*s, bObj.(*accessmgt.UserQuery))
	return s
}
