package resource

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/network/wrapper"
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
