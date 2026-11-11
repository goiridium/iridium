package defaults

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	navigation2 "github.com/goiridium/iridium/core/layout/navigation"
	viewNav "github.com/goiridium/iridium/view/core/navigation"
)

func navigationViews() {
	bootstrap.RegisterNamedView[*navigation2.NavBar](
		views.NavBar, func(u *navigation2.NavBar) (templ.Component, error) {
			return viewNav.NavBar(u), nil
		},
	)

	bootstrap.RegisterNamedView[*navigation2.NavLinkGroup](
		views.NavLinkGroup, func(u *navigation2.NavLinkGroup) (templ.Component, error) {
			return viewNav.NavLinkGroup(u), nil
		},
	)
	bootstrap.RegisterNamedView[*navigation2.NavLink](
		views.NavLink, func(u *navigation2.NavLink) (templ.Component, error) {
			return viewNav.NavLink(u), nil
		},
	)
	bootstrap.RegisterNamedView[*navigation2.NavTopMenu](
		views.NavTopMenu, func(u *navigation2.NavTopMenu) (templ.Component, error) {
			return viewNav.NavTopMenu(u), nil
		},
	)
}
