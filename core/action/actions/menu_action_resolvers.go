package actions

import (
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterMenuResolvers[T core.Model]() {
	registerActionResolverOnce[*MenuActionResolvable[*ctxpanel.PanelMenu, T]](func() {
		registerMenuResolvers[T]()
	})
}

func registerMenuResolvers[T core.Model]() {
	// Register default context creation method for panel menu
	registry.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxpanel.PanelMenu, any], *ctxpanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxpanel.PanelMenu, any]) (*ctxpanel.PanelMenu, error) {
			return &ctxpanel.PanelMenu{
				Context: ctxbase.NewContext(r, w),
			}, nil
		},
	)
	registry.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxpanel.PanelMenu, T], *ctxpanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxpanel.PanelMenu, T]) (*ctxpanel.PanelMenu, error) {
			return &ctxpanel.PanelMenu{
				Context: ctxbase.NewContext(r, w),
			}, nil
		},
	)
}
