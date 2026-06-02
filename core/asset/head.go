package asset

import (
	"context"

	"github.com/a-h/templ"
)

// HeadFunc produces <head> markup for a single request. Unlike the static
// asset registry (Register / RegisterCSSVariables), a HeadFunc runs on EVERY
// render with the live request context, so it can read the authenticated user,
// session, locale, etc. and emit request-specific markup.
//
// Return nil to render nothing for a given request. For any inline
// <style>/<script> you emit, apply the CSP nonce with csp.Nonce(ctx) or it will
// be blocked under CSPMode.
type HeadFunc func(ctx context.Context) templ.Component

// RegisterHead registers a per-request <head> renderer. Call it at boot (before
// app.Serve). Renderers run in registration order, after the static asset tags
// (asset.HeadTags), so they can override earlier styles.
//
//	asset.RegisterHead(func(ctx context.Context) templ.Component {
//	    u := auth.UserFromContext(ctx) // your helper
//	    if u == nil || u.Theme == "" {
//	        return nil
//	    }
//	    return views.ThemeTokens(themeFor(u.Theme), csp.Nonce(ctx))
//	})
func RegisterHead(fn HeadFunc) {
	if fn == nil {
		return
	}
	reg.mu.Lock()
	defer reg.mu.Unlock()
	reg.headFuncs = append(reg.headFuncs, fn)
}

// DynamicHead runs every registered HeadFunc for the current request and
// returns the non-nil components to render. It is invoked by the root template;
// consumers don't call it directly.
func DynamicHead(ctx context.Context) []templ.Component {
	reg.mu.RLock()
	fns := reg.headFuncs
	reg.mu.RUnlock()

	out := make([]templ.Component, 0, len(fns))
	for _, fn := range fns {
		if fn == nil {
			continue
		}
		if c := fn(ctx); c != nil {
			out = append(out, c)
		}
	}
	return out
}
