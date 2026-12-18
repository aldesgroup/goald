// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/iot"
)

type DeviceBootstrapPayloadModelSource struct {
	goald.IBusinessObjectModelSource
}

func ForDeviceBootstrapPayload(srcPath, lastMod string) goald.IBusinessObjectModelSource {
	return &DeviceBootstrapPayloadModelSource{IBusinessObjectModelSource: goald.NewBusinessObjectModelSource(srcPath, "DeviceBootstrapPayload", lastMod)}
}

func (this *DeviceBootstrapPayloadModelSource) NewObject() any {
	return &iot.DeviceBootstrapPayload{}
}

func (this *DeviceBootstrapPayloadModelSource) NewSlice() any {
	return &[]*iot.DeviceBootstrapPayload{}
}

func (this *DeviceBootstrapPayloadModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*iot.DeviceBootstrapPayload)
	*s = append(*s, bObj.(*iot.DeviceBootstrapPayload))
	return s
}
