package panel

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

func GetDefaultHeaderTemplComponents() []templ.Component {
	return []templ.Component{
		bootstrap.MustResolveStaticView(views.ThemeSwitcher),
		//bootstrap.MustResolveStaticView(views.DatabaseNotificationTrigger),
		bootstrap.MustResolveStaticView(views.SidebarSwitcher),
	}
}
