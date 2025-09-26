package resource

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type INavigableResource interface {
	navigation.INavigationGroup
	RegisterRoutes(mux wrapper.IMux)
}

type IResource[T any] interface {
	INavigableResource
	GetTable() table.TableResolvable[T]
	GetForm() form.FormDefinition[T]
	GetHeaderActions() []action.IResolvableAction
	// GetTableActions() []ActionResolvable[T]
	// GetBulkActions() []ActionResolvable[T]
	HasOneSearchableField() bool
	GetDriver() driver.IDriver[T]
	ResolveActions(w http.ResponseWriter, req *http.Request) []action.IActionConcrete
}
