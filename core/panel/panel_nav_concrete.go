package panel

import (
	"github.com/iridiumgo/iridium/core/layout/navigation"
)

// GetNavBar returns the sidebar tree that was resolved with this concrete.
// Panel.Resolve builds it once per request using the request's panel page
// context, so per-request navigation metadata (labels, icons, CanAccess
// locks) is evaluated exactly once per shell render.
func (a *PanelConcrete) GetNavBar() *navigation.NavBar {
	return a.navBarObj
}
