package panel

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	new2 "github.com/iridiumgo/iridium/core/page/new"
)

type PanelPageInstance struct {
	PanelPageConcrete
	new2.BasePageInstance
}

// I think this needs to change to allo GetComponent instead of component. That may not be set correctly...
func (ppi *PanelPageInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.PanelPage, ppi)
}
