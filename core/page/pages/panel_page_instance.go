package pages

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	new2 "github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/internal/registry"
)

type PanelPageInstance struct {
	*PanelPageConcrete
	*new2.BasePageInstance
	// AppContentBool is set when the content is a component of the app's own (a
	// custom page's), whose plain HTML the stylesheet gives a look.
	AppContentBool bool
}

// I think this needs to change to allo GetComponent instead of component. That may not be set correctly...
func (ppi *PanelPageInstance) Component() templ.Component {
	return registry.MustResolveTypedView(views.PanelPage, ppi)
}
