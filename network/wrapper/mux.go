package wrapper

import (
	"context"
	"net/http"

	"github.com/goiridium/iridium/network/routes"
)

type PanelMuxStack struct {
	Root  IMux // root middleware only
	Panel IMux // root + panel (SPA etc.)
	Auth  IMux // root + panel + auth (all protected pages)
	// Login holds the same tiers for the panel's login page, the one at
	// routes.LoginRoute, whose requests they mark as its own
	// (ctxkeys.LoginPage). The pages beneath it get the stack's.
	Login *PanelMuxStack
}

// MuxFor returns the correct mux tier for a page based on its flags.
// This allows pages to specifically request that certain panel middleware is skipped.
// For example, the login page does not want AUTH middleware applied or Panel middleware.
// The tier keeps the stack, so the pages beneath the page get their own tiers (ChildMux).
func (s *PanelMuxStack) MuxFor(pg interface {
	GetSkipPanel() bool
	GetSkipAuth() bool
}) IMux {
	tiers := s
	if s.Login != nil && IsLoginPage(pg) {
		tiers = s.Login
	}
	var tier IMux
	switch {
	case pg.GetSkipPanel() && pg.GetSkipAuth():
		tier = tiers.Root
	case pg.GetSkipAuth():
		tier = tiers.Panel
	default:
		tier = tiers.Auth
	}
	if tier == nil {
		return nil
	}
	return &stackTier{IMux: tier, stack: s}
}

// IsLoginPage reports whether pg is a panel's login page: the page at
// routes.LoginRoute, not one beneath it.
func IsLoginPage(pg any) bool {
	// A panel page's slug is its whole route, and its pattern only what it
	// adds to its parent's. A standalone page has the pattern alone.
	switch pg := pg.(type) {
	case interface{ GetSlug() string }:
		return pg.GetSlug() == routes.LoginRoute
	case interface{ GetRoutePattern() string }:
		return pg.GetRoutePattern() == routes.LoginRoute
	}
	return false
}

// ChildMux returns the mux for a page registered beneath another page on mux
// (a sub-page or nested page). On a tier from MuxFor it is the tier the
// child's own SkipAuth and SkipPanel ask for, with the middleware added to mux
// since (the parent's checks); on any other mux it is mux.
func ChildMux(mux IMux, pg interface {
	GetSkipPanel() bool
	GetSkipAuth() bool
}) IMux {
	if tier, ok := mux.(*stackTier); ok {
		return tier.stack.MuxFor(pg)
	}
	return mux
}

// stackTier is a tier of a PanelMuxStack that keeps the stack. Middleware
// added to the tier is added to every tier of the stack too.
type stackTier struct {
	IMux
	stack *PanelMuxStack
}

func (t *stackTier) WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux {
	return &stackTier{IMux: t.IMux.WithMiddleware(middleware...), stack: t.stack.WithMiddleware(middleware...)}
}

func (t *stackTier) appContext() context.Context { return ContextOf(t.IMux) }

// WithMiddleware returns the stack with middleware added to every tier, for
// the routes of a group of pages whatever tier each page is on.
func (s *PanelMuxStack) WithMiddleware(middleware ...func(http.Handler) http.Handler) *PanelMuxStack {
	wrap := func(mux IMux) IMux {
		if mux == nil {
			return nil
		}
		return mux.WithMiddleware(middleware...)
	}
	wrapped := &PanelMuxStack{Root: wrap(s.Root), Panel: wrap(s.Panel), Auth: wrap(s.Auth)}
	if s.Login != nil {
		wrapped.Login = s.Login.WithMiddleware(middleware...)
	}
	return wrapped
}

// TieredRegisterer is a panel item holding pages of its own (a resource, a
// navigation group). The panel hands it the whole stack so each of its pages
// is registered on the tier its SkipAuth and SkipPanel ask for.
type TieredRegisterer interface {
	RegisterTieredRoutes(stack *PanelMuxStack)
}
