package resource

import (
	"iridium/core/action"
	"iridium/core/driver"
	"iridium/core/form"
	"iridium/core/page"
	"iridium/core/table"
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
	GetHeaderActions() []action.ResolvableAction[T]
	GetPages() []page.FormPage[T]
	//GetTableActions() []ResolvableAction[T]
	//GetBulkActions() []ResolvableAction[T]
	HasOneSearchableField() bool
	GetDriver() driver.Driver[T]
	ResolveActions(w http.ResponseWriter, req *http.Request) []action.ConcreteAction[T]
}
