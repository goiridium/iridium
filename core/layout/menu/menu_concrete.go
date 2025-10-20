package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type MenuConcrete struct {
	Title       string
	MenuActions []*MenuActionConcrete
}

func (mc *MenuConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Menu, mc)
}
