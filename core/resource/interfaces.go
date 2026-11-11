package resource

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/network/wrapper"
)

type INavigableResource interface {
	IPanel.IPanelNavElement
	RegisterRoutes(mux wrapper.IMux)
	IsPanelResource()
}

// IResource is a resource of model T. The pages' tables and forms hold the
// drivers; a resource has none.
type IResource[T core.Model] interface {
	INavigableResource
	GetSubPages() []IPanel.IPanelPage
}
