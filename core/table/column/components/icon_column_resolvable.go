package components

import (
	"github.com/a-h/templ"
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
	IconColumnCellResolvable[T]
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

func (tcr *IconColumnResolvable[T]) IconFn(fn func(ctx *context.TableCellContext[T]) *icon.Icon) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.IconObj, fn)
	return tcr
}

func (tcr *IconColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnResolvable[T], *IconColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.IconColumnResolver, tcr,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY

func (tcr *IconColumnResolvable[T]) State(value string) *IconColumnResolvable[T] {
	tcr.StateCallbackFn = func(val string, ctx *context.TableCellContext[T]) string {
		return value
	}
	return tcr
}

func (tcr *IconColumnResolvable[T]) StateFn(fn func(value string, ctx *context.TableCellContext[T]) string) *IconColumnResolvable[T] {
	tcr.StateCallbackFn = fn
	return tcr
}

func (tcr *IconColumnResolvable[T]) CellAttributes(attrs templ.Attributes) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

func (tcr *IconColumnResolvable[T]) CellAttributesFn(fn func(ctx *context.TableCellContext[T]) templ.Attributes) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

func (tcr *IconColumnResolvable[T]) Label(label string) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

func (tcr *IconColumnResolvable[T]) LabelFn(fn func(ctx *context.ColumnContext) string) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

func (tcr *IconColumnResolvable[T]) Sortable() *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *IconColumnResolvable[T]) SortableFn(fn func(ctx *context.ColumnContext) bool) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

func (tcr *IconColumnResolvable[T]) Searchable() *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

func (tcr *IconColumnResolvable[T]) SearchableFn(fn func(ctx *context.ColumnContext) bool) *IconColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, fn)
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

// END GENERATED METHODS
