// Generated file, do not edit!
package iot

import (
	g "github.com/aldesgroup/goald"
	_ "github.com/aldesgroup/goald/_include/iot/model"
	"github.com/aldesgroup/goald/_include/iot/source"
)

func init() {
	g.In("goald").
		Register(source.ForDevice("features/iot", "2026-12-18T10:07:00+01:00")).
		Register(source.ForDeviceBootstrap("features/iot", "2026-12-18T10:07:01+01:00")).
		Register(source.ForDeviceBootstrapPayload("features/iot", "2026-12-18T10:07:01+01:00")).
		Register(source.ForDeviceBootstrapRequest("features/iot", "2026-12-18T10:07:01+01:00")).
		Register(source.ForDeviceLinkRequest("features/iot", "2026-12-18T10:07:01+01:00")).
		RegisterEnum(source.ForEnumBootstrapStatus("features/iot", "2026-06-02T08:54:37+02:00")).
		RegisterEnum(source.ForEnumDeviceStatus("features/iot", "2026-06-02T08:54:37+02:00"))
}
