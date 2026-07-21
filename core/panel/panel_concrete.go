package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/network/routes"

	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/widget"
)

type PanelConcrete struct {
	id                           string
	path                         string
	resources                    map[string]resource.INavigableResource
	pages                        map[string]IPanel.IPanelPage
	items                        []IPanel.IPanelItem
	widgets                      []widget.IWidgetResolvable
	ThemePath                    string
	navStyle                     NavigationStyle
	middleWare                   []func(next http.Handler) http.Handler
	authMiddleware               []func(next http.Handler) http.Handler
	HeaderActionsArr             []actions.IActionConcrete
	UserMenuObj                  *menu.MenuConcrete
	HeaderTemplComponents        []templ.Component
	PersistedNotificationTrigger templ.Component
	PersistedNotificationCentre  templ.Component
	NavTopMenu                   navigation.NavTopMenu
	TopBarVisibility             TopBarVisibility
	HideCollapser                bool
	navGroupOrder                map[string]int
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
