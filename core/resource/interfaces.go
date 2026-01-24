package resource

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type INavigableResource interface {
	IPanel.IPanelNavElement
	RegisterRoutes(mux wrapper.IMux)
}

type IResource[T core.Model] interface {
	INavigableResource
	GetTable() table.TableResolvable[T]
	GetForm() form.FormDefinitionResolvable[T]
	HasOneSearchableField() bool
	GetDriver() driver.IDriver[T]
}
