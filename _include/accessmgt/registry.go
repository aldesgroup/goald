// Generated file, do not edit!
package accessmgt

import (
	g "github.com/aldesgroup/goald/v2"
	_ "github.com/aldesgroup/goald/v2/_include/accessmgt/model"
	"github.com/aldesgroup/goald/v2/_include/accessmgt/source"
)

func init() {
	g.In("goald").
		Register(source.ForBaseUserProfile("features/accessmgt", "2026-12-18T14:32:31+01:00")).
		Register(source.ForCurrentUser("features/accessmgt", "2026-12-18T14:32:31+01:00")).
		Register(source.ForPermission("features/accessmgt", "2026-12-18T14:32:31+01:00")).
		Register(source.ForPermissionOwner("features/accessmgt", "2026-12-18T14:32:31+01:00")).
		Register(source.ForPrincipal("features/accessmgt", "2026-12-18T14:32:31+01:00")).
		Register(source.ForPrincipalGroup("features/accessmgt", "2026-12-18T14:32:31+01:00")).
		Register(source.ForUser("features/accessmgt", "2026-12-18T14:32:31+01:00")).
		Register(source.ForUserQuery("features/accessmgt", "2026-12-18T14:32:31+01:00"))
}
