package panel

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	new2 "github.com/goiridium/iridium/core/page"
)

type PanelPageInstance struct {
	*PanelPageConcrete
	*new2.BasePageInstance
}

// I think this needs to change to allo GetComponent instead of component. That may not be set correctly...
func (ppi *PanelPageInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.PanelPage, ppi)
}
