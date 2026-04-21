package hooks

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
)

func RegisterHooks() {
	bootstrap.RegisterStaticView(RootTop, templ.NopComponent)
	bootstrap.RegisterStaticView(RootBottom, templ.NopComponent)
	bootstrap.RegisterStaticView(ContentTop, templ.NopComponent)
	bootstrap.RegisterStaticView(ContentBottom, templ.NopComponent)
	bootstrap.RegisterStaticView(ActionAfter, templ.NopComponent)
	bootstrap.RegisterStaticView(ActionBefore, templ.NopComponent)
}
