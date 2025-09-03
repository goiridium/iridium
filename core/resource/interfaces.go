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

type ResourceInterface interface {
	navigation.NavigationGroup
	RegisterRoutes(mux wrapper.Mux)
}

type Resource[T any] interface {
	ResourceInterface
	GetTable() table.ResolvableTable[T]
	GetForm() form.ResolvableForm[T]
	GetHeaderActions() []action.IResolvableAction
	// GetTableActions() []ResolvableAction[T]
	// GetBulkActions() []ResolvableAction[T]
	HasOneSearchableField() bool
	GetDriver() driver.Driver[T]
	ResolveActions(w http.ResponseWriter, req *http.Request) []action.IConcreteAction
}
