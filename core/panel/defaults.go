package panel

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

func GetDefaultHeaderTemplComponents(hideThemeSwitcher, hideSidebarSwitcher bool) []templ.Component {
	components := make([]templ.Component, 0, 2)
	if !hideThemeSwitcher {
		components = append(components, registry.MustResolveStaticView(viewname.ThemeSwitcher))
	}
	if !hideSidebarSwitcher {
		components = append(components, registry.MustResolveStaticView(viewname.SidebarSwitcher))
	}
	return components
}
