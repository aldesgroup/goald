// Generated file, do not edit!
package accessmgt

import (
	g "github.com/aldesgroup/goald"
	_ "github.com/aldesgroup/goald/_include/accessmgt/model"
	"github.com/aldesgroup/goald/_include/accessmgt/source"
)

func init() {
	g.In("goald").
		Register(source.ForBaseUserProfile("features/accessmgt", "2026-12-04T10:52:05+01:00")).
		Register(source.ForCurrentUser("features/accessmgt", "2026-12-04T10:52:05+01:00")).
		Register(source.ForPermission("features/accessmgt", "2026-12-04T10:52:05+01:00")).
		Register(source.ForPermissionOwner("features/accessmgt", "2026-12-04T10:52:05+01:00")).
		Register(source.ForPrincipal("features/accessmgt", "2026-12-04T16:14:09+01:00")).
		Register(source.ForPrincipalGroup("features/accessmgt", "2026-12-04T10:52:05+01:00")).
		Register(source.ForUser("features/accessmgt", "2026-12-04T11:16:53+01:00")).
		Register(source.ForUserQuery("features/accessmgt", "2026-12-04T10:52:05+01:00"))
}
