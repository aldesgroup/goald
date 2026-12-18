// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald"
	"github.com/aldesgroup/goald/features/iot"
)

type DeviceStatusEnumSource struct {
	goald.IEnumSource
}

func ForEnumDeviceStatus(srcPath, lastMod string) goald.IEnumSource {
	return &DeviceStatusEnumSource{IEnumSource: goald.NewEnumSource(srcPath, "DeviceStatus", lastMod)}
}

func (this *DeviceStatusEnumSource) NewEnumValue() goald.IEnum {
	return iot.DeviceStatus(0)
}
