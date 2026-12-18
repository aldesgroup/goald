// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/i18n"
)

type LanguageEnumSource struct {
	goald.IEnumSource
}

func ForEnumLanguage(srcPath, lastMod string) goald.IEnumSource {
	return &LanguageEnumSource{IEnumSource: goald.NewEnumSource(srcPath, "Language", lastMod)}
}

func (this *LanguageEnumSource) NewEnumValue() goald.IEnum {
	return i18n.Language(0)
}
