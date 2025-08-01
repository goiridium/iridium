package resource

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/table"
	"net/http"
)

type ResourceInterface interface {
	GetName() string
	GetSlug() string
	GetIcon() string
}

type ResourcePageProvider[T any] interface {
	GetPages() []page.FormPage[T]
}

type Resource[T any] interface {
	ResourceInterface
	GetTable() table.ResolvableTable[T]
	GetForm() form.ResolvableForm[T]
	GetHeaderActions() []action.IResolvableAction
	GetPages() []page.FormPage[T]
	//GetTableActions() []ResolvableAction[T]
	//GetBulkActions() []ResolvableAction[T]
	HasOneSearchableField() bool
	GetDriver() driver.Driver[T]
	ResolveActions(w http.ResponseWriter, req *http.Request) []action.IConcreteAction
}
