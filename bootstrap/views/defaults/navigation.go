package defaults

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/views"
	navigation2 "github.com/goiridium/iridium/core/layout/navigation"
	viewNav "github.com/goiridium/iridium/view/core/navigation"
)

func navigationViews() {
	register(
		views.NavBar, func(u *navigation2.NavBar) (templ.Component, error) {
			return viewNav.NavBar(u), nil
		},
	)

	register(
		views.NavLinkGroup, func(u *navigation2.NavLinkGroup) (templ.Component, error) {
			return viewNav.NavLinkGroup(u), nil
		},
	)
	register(
		views.NavLink, func(u *navigation2.NavLink) (templ.Component, error) {
			return viewNav.NavLink(u), nil
		},
	)
	register(
		views.NavTopMenu, func(u *navigation2.NavTopMenu) (templ.Component, error) {
			return viewNav.NavTopMenu(u), nil
		},
	)
}
