package defaults

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/view/blocks/static"
)

func staticViews() {
	bootstrap.RegisterStaticView(views.ThemeSwitcher, static.ThemeSwitcher())
	bootstrap.RegisterStaticView(views.SidebarSwitcher, static.SidebarSwitcher())
	bootstrap.RegisterStaticView(views.DatabaseNotificationTrigger, static.DatabaseNotificationTrigger())
	bootstrap.RegisterStaticView(views.SidebarCollapser, static.SidebarCollapser())
}
