package panel

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

func GetDefaultHeaderTemplComponents(hideThemeSwitcher, hideSidebarSwitcher bool) []templ.Component {
	components := make([]templ.Component, 0, 2)
	if !hideThemeSwitcher {
		components = append(components, bootstrap.MustResolveStaticView(views.ThemeSwitcher))
	}
	if !hideSidebarSwitcher {
		components = append(components, bootstrap.MustResolveStaticView(views.SidebarSwitcher))
	}
	return components
}
