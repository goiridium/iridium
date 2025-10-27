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

type TextColumnResolvable[T any] struct {
	column.ColumnResolvable[T]
	TextColumnCellResolvable[T]
}

func NewTextColumnResolvable[T any](name string) *TextColumnResolvable[T] {
	return &TextColumnResolvable[T]{
		ColumnResolvable: *column.NewResolvableColumn[T](name),
	}
}

func (tcr *TextColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*TextColumnResolvable[T], *TextColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.TextColumnResolver, tcr,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY

func (tcr *TextColumnResolvable[T]) State(value string) *TextColumnResolvable[T] {
	tcr.StateCallbackFn = func(val string, ctx *context.TableCellContext[T]) string {
		return value
	}
	return tcr
}

func (tcr *TextColumnResolvable[T]) StateFn(fn func(value string, ctx *context.TableCellContext[T]) string) *TextColumnResolvable[T] {
	tcr.StateCallbackFn = fn
	return tcr
}

func (tcr *TextColumnResolvable[T]) CellAttributes(attrs templ.Attributes) *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

func (tcr *TextColumnResolvable[T]) CellAttributesFn(fn func(ctx *context.TableCellContext[T]) templ.Attributes) *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

func (tcr *TextColumnResolvable[T]) Label(label string) *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

func (tcr *TextColumnResolvable[T]) LabelFn(fn func(ctx *context.ColumnContext) string) *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

func (tcr *TextColumnResolvable[T]) Sortable() *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *TextColumnResolvable[T]) SortableFn(fn func(ctx *context.ColumnContext) bool) *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

func (tcr *TextColumnResolvable[T]) Searchable() *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

func (tcr *TextColumnResolvable[T]) SearchableFn(fn func(ctx *context.ColumnContext) bool) *TextColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, fn)
	return tcr
}

func (tcr *TextColumnResolvable[T]) GormSortQuery(fn func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *TextColumnResolvable[T] {
	tcr.GormSortQueryFn = fn
	return tcr
}

func (tcr *TextColumnResolvable[T]) GormSearchQuery(fn func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *TextColumnResolvable[T] {
	tcr.GormSearchQueryFn = fn
	return tcr
}

func (tcr *TextColumnResolvable[T]) ArraySortQuery(fn func(items []T, ctx *context.ColumnSortQueryContext) []T) *TextColumnResolvable[T] {
	tcr.ArraySortQueryFn = fn
	return tcr
}

func (tcr *TextColumnResolvable[T]) ArraySearchQuery(fn func(items []T, ctx *context.ColumnSearchQueryContext) []T) *TextColumnResolvable[T] {
	tcr.ArraySearchQueryFn = fn
	return tcr
}

func (tcr *TextColumnResolvable[T]) ApiSortQuery(fn func(params map[string]string, ctx *context.ColumnSortQueryContext)) *TextColumnResolvable[T] {
	tcr.ApiSortQueryFn = fn
	return tcr
}

func (tcr *TextColumnResolvable[T]) ApiSearchQuery(fn func(params map[string]string, ctx *context.ColumnSearchQueryContext)) *TextColumnResolvable[T] {
	tcr.ApiSearchQueryFn = fn
	return tcr
}

// END GENERATED METHODS
