package resource

import (
	"net/http"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/layout/navigation"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/wrapper"
)

type INavigableResource interface {
	navigation.INavigationGroup
	RegisterRoutes(mux wrapper.IMux)
}

type IResource[T any] interface {
	INavigableResource
	GetTable() table.TableResolvable[T]
	GetForm() form.FormResolvable[T]
	GetHeaderActions() []action.IResolvableAction
	// GetTableActions() []ActionResolvable[T]
	// GetBulkActions() []ActionResolvable[T]
	HasOneSearchableField() bool
	GetDriver() driver.IDriver[T]
	ResolveActions(w http.ResponseWriter, req *http.Request) []action.IActionConcrete
}
