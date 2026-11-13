package defaults

import (
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/view/blocks/static"
)

func staticViews() {
	registry.RegisterStaticView(views.ThemeSwitcher, static.ThemeSwitcher())
	registry.RegisterStaticView(views.SidebarSwitcher, static.SidebarSwitcher())
	registry.RegisterStaticView(views.SidebarCollapser, static.SidebarCollapser())
}
