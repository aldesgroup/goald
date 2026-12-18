// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/accessmgt"
)

type CurrentUserModelSource struct {
	goald.IBusinessObjectModelSource
}

func ForCurrentUser(srcPath, lastMod string) goald.IBusinessObjectModelSource {
	return &CurrentUserModelSource{IBusinessObjectModelSource: goald.NewBusinessObjectModelSource(srcPath, "CurrentUser", lastMod)}
}

func (this *CurrentUserModelSource) NewObject() any {
	return &accessmgt.CurrentUser{}
}

func (this *CurrentUserModelSource) NewSlice() any {
	return &[]*accessmgt.CurrentUser{}
}

func (this *CurrentUserModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*accessmgt.CurrentUser)
	*s = append(*s, bObj.(*accessmgt.CurrentUser))
	return s
}
