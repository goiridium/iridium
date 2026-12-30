package page

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type BasePageInstance struct {
	Name       string
	Slug       string
	ContentObj templ.Component
}

func (bpi *BasePageInstance) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.BasePage, bpi)
}
