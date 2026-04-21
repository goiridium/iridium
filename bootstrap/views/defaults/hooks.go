package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

func registerHooks() {
	bootstrap.RegisterStaticView(views.HookTopOfPage, templ.NopComponent)
	bootstrap.RegisterStaticView(views.HookHeaderActionsAfter, templ.NopComponent)
	bootstrap.RegisterStaticView(views.HookHeaderActionsBefore, templ.NopComponent)
}
