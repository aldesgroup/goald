// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/i18n"
)

type TranslationModelSource struct {
	goald.IBusinessObjectModelSource
}

func ForTranslation(srcPath, lastMod string) goald.IBusinessObjectModelSource {
	return &TranslationModelSource{IBusinessObjectModelSource: goald.NewBusinessObjectModelSource(srcPath, "Translation", lastMod)}
}

func (this *TranslationModelSource) NewObject() any {
	return &i18n.Translation{}
}

func (this *TranslationModelSource) NewSlice() any {
	return &[]*i18n.Translation{}
}

func (this *TranslationModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*i18n.Translation)
	*s = append(*s, bObj.(*i18n.Translation))
	return s
}
