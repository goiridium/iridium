package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	navigation2 "github.com/iridiumgo/iridium/core/layout/navigation"
	viewNav "github.com/iridiumgo/iridium/view/layout/navigation"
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
	bootstrap.RegisterStaticView(views.NavHeader, viewNav.NavigationHeader())
	bootstrap.RegisterStaticView(views.NavSideBarFooter, viewNav.NavSideBarFooter())
	bootstrap.RegisterStaticView(views.NavTopBarFooter, viewNav.NavTopBarFooter())

}
