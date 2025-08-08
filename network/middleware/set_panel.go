package middleware

import (
	"context"
	"github.com/asosick/iridium/core/registry"
	"github.com/asosick/iridium/network/helpers"
	"net/http"
)

func SetPanel(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panelSegment := helpers.GetFirstSegment(r)
		p, found := registry.Registry.GetPanel(panelSegment)
		if !found {
			http.NotFound(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), "panel", p)
		ctx = context.WithValue(ctx, "panelPath", "/"+panelSegment)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
