package actions

import (
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterMenuResolvers[T core.Model]() {
	registerActionResolverOnce[*MenuActionResolvable[*ctxPanel.PanelMenu, T]](func() {
		registerMenuResolvers[T]()
	})
}

func registerMenuResolvers[T core.Model]() {
	// Register default context creation method for panel menu
	registry.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxPanel.PanelMenu, any], *ctxPanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxPanel.PanelMenu, any]) (*ctxPanel.PanelMenu, error) {
			return &ctxPanel.PanelMenu{
				Context: ctxBase.NewContext(r, w),
			}, nil
		},
	)
	registry.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxPanel.PanelMenu, T], *ctxPanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxPanel.PanelMenu, T]) (*ctxPanel.PanelMenu, error) {
			return &ctxPanel.PanelMenu{
				Context: ctxBase.NewContext(r, w),
			}, nil
		},
	)
}
