package wrapper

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
