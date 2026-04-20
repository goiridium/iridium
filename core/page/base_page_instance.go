package page

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type BasePageInstance struct {
	Name       string
	Slug       string
	ContentObj templ.Component
}

func (bpi *BasePageInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.BasePage, bpi)
}
