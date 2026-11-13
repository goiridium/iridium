package panel

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/internal/registry"
)

func GetDefaultHeaderTemplComponents(hideThemeSwitcher, hideSidebarSwitcher bool) []templ.Component {
	components := make([]templ.Component, 0, 2)
	if !hideThemeSwitcher {
		components = append(components, registry.MustResolveStaticView(views.ThemeSwitcher))
	}
	if !hideSidebarSwitcher {
		components = append(components, registry.MustResolveStaticView(views.SidebarSwitcher))
	}
	return components
}
