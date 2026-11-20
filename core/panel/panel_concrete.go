package panel

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/network/routes"
)

type PanelConcrete struct {
	id                           string
	path                         string
	ThemePath                    string
	navStyle                     NavigationStyle
	HeaderActionsArr             []actions.IActionConcrete
	UserMenuObj                  *menu.MenuConcrete
	HeaderTemplComponents        []templ.Component
	PersistedNotificationTrigger templ.Component
	PersistedNotificationCentre  templ.Component
	NavTopMenu                   navigation.NavTopMenu
	TopBarVisibility             TopBarVisibility
	HideCollapser                bool
	HideSidebarSwitcher          bool
	SidebarStyle                 SidebarStyle
	navBarObj                    *navigation.NavBar
}

func (p *PanelConcrete) GetID() string {
	return p.id
}
func (p *PanelConcrete) GetPath() string {
	return p.path
}

func (p *PanelConcrete) GetSSERoute() string {
	return p.path + routes.SSERoute
}

func (p *PanelConcrete) GetNavStyle() string {
	return string(p.navStyle)
}
