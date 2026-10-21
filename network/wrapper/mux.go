package wrapper

import "net/http"

type PanelMuxStack struct {
	Root  IMux // root middleware only
	Panel IMux // root + panel (SPA etc.)
	Auth  IMux // root + panel + auth (all protected pages)
}

// MuxFor returns the correct mux tier for a page based on its flags.
// This allows pages to specifically request that certain panel middleware is skipped.
// For example, the login page does not want AUTH middleware applied or Panel middleware.
func (s *PanelMuxStack) MuxFor(pg interface {
	GetSkipPanel() bool
	GetSkipAuth() bool
}) IMux {
	switch {
	case pg.GetSkipPanel() && pg.GetSkipAuth():
		return s.Root
	case pg.GetSkipAuth():
		return s.Panel
	default:
		return s.Auth
	}
}

// WithMiddleware returns the stack with middleware added to every tier, for
// the routes of a group of pages whatever tier each page is on.
func (s *PanelMuxStack) WithMiddleware(middleware ...func(http.Handler) http.Handler) *PanelMuxStack {
	wrap := func(mux IMux) IMux {
		if mux == nil {
			return nil
		}
		return mux.WithMiddleware(middleware...)
	}
	return &PanelMuxStack{Root: wrap(s.Root), Panel: wrap(s.Panel), Auth: wrap(s.Auth)}
}

// TieredRegisterer is a panel item holding pages of its own (a resource, a
// navigation group). The panel hands it the whole stack so each of its pages
// is registered on the tier its SkipAuth and SkipPanel ask for.
type TieredRegisterer interface {
	RegisterTieredRoutes(stack *PanelMuxStack)
}
