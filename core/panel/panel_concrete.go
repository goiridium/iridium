package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/layout/menu"

	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type PanelConcrete struct {
	id                    string
	path                  string
	resources             map[string]resource.INavigableResource
	pages                 map[string]panel.IPanelPageResolvable
	widgets               []widget.IWidgetResolvable
	themePath             string
	navStyle              NavigationStyle
	middleWare            []func(next http.Handler) http.Handler
	authMiddleware        []func(next http.Handler) http.Handler
	baseMux               *http.ServeMux
	PanelMux              wrapper.IMux
	HeaderActionsArr      []*actions.ActionConcrete
	UserMenuObj           *menu.MenuConcrete
	HeaderTemplComponents []templ.Component
}

func (p *PanelConcrete) GetNavStyle() string {
	return string(p.navStyle)
}
