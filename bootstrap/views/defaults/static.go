package defaults

import (
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/view/blocks/static"
)

func staticViews() {
	bootstrap.RegisterStaticView(views.ThemeSwitcher, static.ThemeSwitcher())
	bootstrap.RegisterStaticView(views.SidebarSwitcher, static.SidebarSwitcher())
	bootstrap.RegisterStaticView(views.SidebarCollapser, static.SidebarCollapser())
}
