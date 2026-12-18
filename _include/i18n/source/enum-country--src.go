// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/i18n"
)

type CountryEnumSource struct {
	goald.IEnumSource
}

func ForEnumCountry(srcPath, lastMod string) goald.IEnumSource {
	return &CountryEnumSource{IEnumSource: goald.NewEnumSource(srcPath, "Country", lastMod)}
}

func (this *CountryEnumSource) NewEnumValue() goald.IEnum {
	return i18n.Country(0)
}
