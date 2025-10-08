package column

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
)

type IColumnInstance[T any] interface {
	IColumn[T]
	Component() templ.Component
}

type IColumnConcrete[T any] interface {
	IColumn[T]
	Resolve(ctx *context.TableCellContext[T]) IColumnInstance[T]
}

type IColumn[T any] interface {
	GetKey() string
	GetLabel() string
	GetSortable() bool
	GetSearchable() bool
	GetWidth() string
	GetAttributes() templ.Attributes

	// Query methods - returns nil if not supported
	GetGormSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	GetGormSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	GetArraySearchQuery() func(items []T, ctx *context.ColumnSearchQueryContext) []T
	GetArraySortQuery() func(items []T, ctx *context.ColumnSortQueryContext) []T
	GetApiSearchQuery() func(params map[string]string, ctx *context.ColumnSearchQueryContext)
	GetApiSortQuery() func(params map[string]string, ctx *context.ColumnSortQueryContext)
}
