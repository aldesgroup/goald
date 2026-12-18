// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/accessmgt"
)

type PrincipalGroupModelSource struct {
	goald.IBusinessObjectModelSource
}

func ForPrincipalGroup(srcPath, lastMod string) goald.IBusinessObjectModelSource {
	return &PrincipalGroupModelSource{IBusinessObjectModelSource: goald.NewBusinessObjectModelSource(srcPath, "PrincipalGroup", lastMod)}
}

func (this *PrincipalGroupModelSource) NewObject() any {
	return &accessmgt.PrincipalGroup{}
}

func (this *PrincipalGroupModelSource) NewSlice() any {
	return &[]*accessmgt.PrincipalGroup{}
}

func (this *PrincipalGroupModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*accessmgt.PrincipalGroup)
	*s = append(*s, bObj.(*accessmgt.PrincipalGroup))
	return s
}
