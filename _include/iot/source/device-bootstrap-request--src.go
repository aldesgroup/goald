// Generated file, do not edit!
package source

import (
	"github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/features/iot"
)

type DeviceBootstrapRequestModelSource struct {
	goald.IBusinessObjectModelSource
}

func ForDeviceBootstrapRequest(srcPath, lastMod string) goald.IBusinessObjectModelSource {
	return &DeviceBootstrapRequestModelSource{IBusinessObjectModelSource: goald.NewBusinessObjectModelSource(srcPath, "DeviceBootstrapRequest", lastMod)}
}

func (this *DeviceBootstrapRequestModelSource) NewObject() any {
	return &iot.DeviceBootstrapRequest{}
}

func (this *DeviceBootstrapRequestModelSource) NewSlice() any {
	return &[]*iot.DeviceBootstrapRequest{}
}

func (this *DeviceBootstrapRequestModelSource) AppendToSlice(slicePtr any, bObj any) any {
	s := slicePtr.(*[]*iot.DeviceBootstrapRequest)
	*s = append(*s, bObj.(*iot.DeviceBootstrapRequest))
	return s
}
