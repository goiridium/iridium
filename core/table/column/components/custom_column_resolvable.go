package components

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/util"
)

type CustomColumnResolvable[T any] struct {
	column.ColumnResolvable[T]
	CustomColumnCellResolvable[T]
}

func NewCustomColumnResolvable[T any](name string) *CustomColumnResolvable[T] {
	return &CustomColumnResolvable[T]{
		ColumnResolvable: *column.NewResolvableColumn[T](name),
	}
}

// Local

func (cc *CustomColumnResolvable[T]) Component(component templ.Component) *CustomColumnResolvable[T] {
	util.SetFieldValue(&cc.TemplComponent, component)
	return cc
}

func (cc *CustomColumnResolvable[T]) ComponentFn(fn func(ctx *context.TableCellContext[T]) templ.Component) *CustomColumnResolvable[T] {
	util.SetFieldValue(&cc.TemplComponent, fn)
	return cc
}

func (tcr *CustomColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*CustomColumnResolvable[T], *CustomColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.CustomColumnResolver, tcr,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY

func (tcr *CustomColumnResolvable[T]) State(value string) *CustomColumnResolvable[T] {
	tcr.StateCallbackFn = func(val string, ctx *context.TableCellContext[T]) string {
		return value
	}
	return tcr
}

func (tcr *CustomColumnResolvable[T]) StateFn(fn func(value string, ctx *context.TableCellContext[T]) string) *CustomColumnResolvable[T] {
	tcr.StateCallbackFn = fn
	return tcr
}

func (tcr *CustomColumnResolvable[T]) CellAttributes(attrs templ.Attributes) *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) CellAttributesFn(fn func(ctx *context.TableCellContext[T]) templ.Attributes) *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) Label(label string) *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) LabelFn(fn func(ctx *context.ColumnContext) string) *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) Sortable() *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) SortableFn(fn func(ctx *context.ColumnContext) bool) *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) Searchable() *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) SearchableFn(fn func(ctx *context.ColumnContext) bool) *CustomColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, fn)
	return tcr
}

func (tcr *CustomColumnResolvable[T]) GormSortQuery(fn func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *CustomColumnResolvable[T] {
	tcr.GormSortQueryFn = fn
	return tcr
}

func (tcr *CustomColumnResolvable[T]) GormSearchQuery(fn func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *CustomColumnResolvable[T] {
	tcr.GormSearchQueryFn = fn
	return tcr
}

func (tcr *CustomColumnResolvable[T]) ArraySortQuery(fn func(items []T, ctx *context.ColumnSortQueryContext) []T) *CustomColumnResolvable[T] {
	tcr.ArraySortQueryFn = fn
	return tcr
}

func (tcr *CustomColumnResolvable[T]) ArraySearchQuery(fn func(items []T, ctx *context.ColumnSearchQueryContext) []T) *CustomColumnResolvable[T] {
	tcr.ArraySearchQueryFn = fn
	return tcr
}

func (tcr *CustomColumnResolvable[T]) ApiSortQuery(fn func(params map[string]string, ctx *context.ColumnSortQueryContext)) *CustomColumnResolvable[T] {
	tcr.ApiSortQueryFn = fn
	return tcr
}

func (tcr *CustomColumnResolvable[T]) ApiSearchQuery(fn func(params map[string]string, ctx *context.ColumnSearchQueryContext)) *CustomColumnResolvable[T] {
	tcr.ApiSearchQueryFn = fn
	return tcr
}

// END GENERATED METHODS
