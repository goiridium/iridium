package actions

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
)

func RegisterMenuResolvers[T core.Model]() {
	registerActionResolverOnce[*MenuActionResolvable[*ctxPanel.PanelMenu, T]](func() {
		registerMenuResolvers[T]()
	})
}

func registerMenuResolvers[T core.Model]() {
	// Register default context creation method for panel menu
	bootstrap.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxPanel.PanelMenu, any], *ctxPanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxPanel.PanelMenu, any]) (*ctxPanel.PanelMenu, error) {
			return &ctxPanel.PanelMenu{
				Context: context.NewContext(r, w),
			}, nil
		},
	)
	bootstrap.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxPanel.PanelMenu, T], *ctxPanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxPanel.PanelMenu, T]) (*ctxPanel.PanelMenu, error) {
			return &ctxPanel.PanelMenu{
				Context: context.NewContext(r, w),
			}, nil
		},
	)
}
