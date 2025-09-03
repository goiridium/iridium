package middleware

import (
	"context"
	"net/http"

	"github.com/asosick/iridium/core/context/ctxkeys"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/registry"
	"github.com/asosick/iridium/network/helpers"
)

func SetPanel(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			panelSegment := helpers.GetFirstSegment(r)
			p, found := registry.Registry.GetPanel(panelSegment)
			if !found {
				http.NotFound(w, r)
				return
			}
			ctx := context.WithValue(r.Context(), ctxkeys.Panel, p)
			ctx = context.WithValue(ctx, ctxkeys.PanelPath, "/"+panelSegment)
			logger.Debug("Set panel to %s", panelSegment)
			next.ServeHTTP(w, r.WithContext(ctx))

		},
	)
}
