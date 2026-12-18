// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/iot"
)

type BootstrapStatusEnumSource struct {
	goald.IEnumSource
}

func ForEnumBootstrapStatus(srcPath, lastMod string) goald.IEnumSource {
	return &BootstrapStatusEnumSource{IEnumSource: goald.NewEnumSource(srcPath, "BootstrapStatus", lastMod)}
}

func (this *BootstrapStatusEnumSource) NewEnumValue() goald.IEnum {
	return iot.BootstrapStatus(0)
}
