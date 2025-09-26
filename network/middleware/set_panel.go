package middleware

import (
	"context"
	"net/http"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel_registry"
	"github.com/iridiumgo/iridium/network/helpers"
)

func SetPanel(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			panelSegment := helpers.GetFirstSegment(r)
			p, found := panel_registry.Registry.GetPanel(panelSegment)
			if !found {
				http.NotFound(w, r)
				return
			}
			ctx := context.WithValue(r.Context(), ctxkeys.Panel, p)
			ctx = context.WithValue(ctx, ctxkeys.PanelPath, "/"+panelSegment)
			next.ServeHTTP(w, r.WithContext(ctx))
		},
	)
}
