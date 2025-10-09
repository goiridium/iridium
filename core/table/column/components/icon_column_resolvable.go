package components

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/util"
)

type IconColumnResolvable[T any] struct {
	column.ColumnResolvable[T]
	IconObj util.Resolvable[*context.ColumnContext, *icon.Icon]
}

func NewIconColumnResolvable[T any](name string) *IconColumnResolvable[T] {
	return &IconColumnResolvable[T]{
		ColumnResolvable: *column.NewResolvableColumn[T](name),
	}
}

func (tcr *IconColumnResolvable[T]) Icon(icon *icon.Icon) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.IconObj, icon)
	return tcr
}

func (tcr *IconColumnResolvable[T]) IconFn(fn func(ctx *context.ColumnContext) *icon.Icon) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.IconObj, fn)
	return tcr
}

// Inherited

func (tcr *IconColumnResolvable[T]) Sortable() *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *IconColumnResolvable[T]) Searchable() *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

func (tcr *IconColumnResolvable[T]) GormSortQuery(fn func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *IconColumnResolvable[T] {
	tcr.GormSortQueryFn = fn
	return tcr
}

func (tcr *IconColumnResolvable[T]) GormSearchQuery(fn func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *IconColumnResolvable[T] {
	tcr.GormSearchQueryFn = fn
	return tcr
}

func (tcr *IconColumnResolvable[T]) ArraySortQuery(fn func(items []T, ctx *context.ColumnSortQueryContext) []T) *IconColumnResolvable[T] {
	tcr.ArraySortQueryFn = fn
	return tcr
}

func (tcr *IconColumnResolvable[T]) ArraySearchQuery(fn func(items []T, ctx *context.ColumnSearchQueryContext) []T) *IconColumnResolvable[T] {
	tcr.ArraySearchQueryFn = fn
	return tcr
}

func (tcr *IconColumnResolvable[T]) ApiSortQuery(fn func(params map[string]string, ctx *context.ColumnSortQueryContext)) *IconColumnResolvable[T] {
	tcr.ApiSortQueryFn = fn
	return tcr
}

func (tcr *IconColumnResolvable[T]) ApiSearchQuery(fn func(params map[string]string, ctx *context.ColumnSearchQueryContext)) *IconColumnResolvable[T] {
	tcr.ApiSearchQueryFn = fn
	return tcr
}

func (tcr *IconColumnResolvable[T]) GetKey() string {
	return tcr.Key
}

func (tcr *IconColumnResolvable[T]) IsHidden() bool {
	return false
}

func (tcr *IconColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnResolvable[T], *IconColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.IconColumnResolver, tcr,
	)
}
