// Generated file, do not edit!
package accessmgt

import (
	g "github.com/aldesgroup/goald"
	_ "github.com/aldesgroup/goald/_include/accessmgt/model"
	"github.com/aldesgroup/goald/_include/accessmgt/source"
)

func init() {
	g.In("goald").
		Register(source.ForBaseUserProfile("features/accessmgt", "2026-11-27T10:36:46+01:00")).
		Register(source.ForCurrentUser("features/accessmgt", "2026-11-26T10:09:12+01:00")).
		Register(source.ForPermission("features/accessmgt", "2026-11-25T15:04:53+01:00")).
		Register(source.ForPermissionOwner("features/accessmgt", "2026-11-25T15:04:53+01:00")).
		Register(source.ForPrincipal("features/accessmgt", "2026-11-27T11:07:18+01:00")).
		Register(source.ForPrincipalGroup("features/accessmgt", "2026-11-27T11:12:44+01:00")).
		Register(source.ForUser("features/accessmgt", "2026-11-27T11:09:19+01:00")).
		Register(source.ForUserQuery("features/accessmgt", "2026-11-27T11:11:16+01:00"))
}
