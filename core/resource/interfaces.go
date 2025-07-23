package resource

import (
	"iridium/core/action"
	"iridium/core/form"
	"iridium/core/table"
)

type ResourceInterface interface {
	GetModel() interface{}
	GetName() string
	GetSlug() string
	GetIcon() string
}

type ResourcePageProvider[T any] interface {
	GetPages() []BaseResourcePage[T]
}

type Resource[T any] interface {
	ResourceInterface
	GetTable() table.Table[T]
	GetForm() form.BaseResourceForm[T]
	GetHeaderActions() []action.ConcreteAction[T]
	GetPages() []BaseResourcePage[T]
	//GetTableActions() []ConcreteAction[T]
	//GetBulkActions() []ConcreteAction[T]
	HasOneSearchableField() bool
}
