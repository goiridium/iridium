package page

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/internal/registry"
)

type BasePageInstance struct {
	Name       string
	Slug       string
	ContentObj templ.Component
}

func (bpi *BasePageInstance) Component() templ.Component {
	return registry.MustResolveTypedView(views.BasePage, bpi)
}
