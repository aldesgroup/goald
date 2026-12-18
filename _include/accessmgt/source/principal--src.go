// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/accessmgt"
)

type PrincipalModelSource struct {
	goald.IBusinessObjectModelSource
}

func ForPrincipal(srcPath, lastMod string) goald.IBusinessObjectModelSource {
	return &PrincipalModelSource{IBusinessObjectModelSource: goald.NewBusinessObjectModelSource(srcPath, "Principal", lastMod)}
}

func (this *PrincipalModelSource) NewObject() any {
	return &accessmgt.Principal{}
}

func (this *PrincipalModelSource) NewSlice() any {
	return &[]*accessmgt.Principal{}
}

func (this *PrincipalModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*accessmgt.Principal)
	*s = append(*s, bObj.(*accessmgt.Principal))
	return s
}
