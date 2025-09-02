package resource

import (
	"net/http"

	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
	form2 "github.com/asosick/iridium/core/page/form"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/wrapper"
)

type ResourceInterface interface {
	GetName() string
	GetSlug() string
	GetIcon() *icon.Icon
	GetPages() []page.IResolvablePanelPage
	RegisterRoutes(mux wrapper.Mux)
}

type ResourcePageProvider[T any] interface {
	GetPages() []form2.FormPage[T]
}

type Resource[T any] interface {
	ResourceInterface
	GetTable() table.ResolvableTable[T]
	GetForm() form.ResolvableForm[T]
	GetHeaderActions() []action.IResolvableAction
	GetPages() []page.IResolvablePanelPage
	// GetTableActions() []ResolvableAction[T]
	// GetBulkActions() []ResolvableAction[T]
	HasOneSearchableField() bool
	GetDriver() driver.Driver[T]
	ResolveActions(w http.ResponseWriter, req *http.Request) []action.IConcreteAction
}
