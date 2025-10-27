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

type ImageColumnResolvable[T any] struct {
	column.ColumnResolvable[T]
	ImageColumnCellResolvable[T]
}

func NewImageColumnResolvable[T any](name string) *ImageColumnResolvable[T] {
	return &ImageColumnResolvable[T]{
		ColumnResolvable: *column.NewResolvableColumn[T](name),
	}
}

// Local Setters

func (icr *ImageColumnResolvable[T]) Path(path string) *ImageColumnResolvable[T] {
	util.SetFieldValue(&icr.PathStr, path)
	return icr
}

func (icr *ImageColumnResolvable[T]) PathFn(fn func(ctx *context.TableCellContext[T]) string) *ImageColumnResolvable[T] {
	util.SetFieldValue(&icr.PathStr, fn)
	return icr
}

func (icr *ImageColumnResolvable[T]) AltPath(path string) *ImageColumnResolvable[T] {
	util.SetFieldValue(&icr.AltPathStr, path)
	return icr
}

func (icr *ImageColumnResolvable[T]) AltPathFn(fn func(ctx *context.TableCellContext[T]) string) *ImageColumnResolvable[T] {
	util.SetFieldValue(&icr.AltPathStr, fn)
	return icr
}

func (icr *ImageColumnResolvable[T]) Rounded() *ImageColumnResolvable[T] {
	util.SetFieldValue(&icr.RoundedBool, true)
	return icr
}

func (icr *ImageColumnResolvable[T]) RoundedFn(fn func(ctx *context.TableCellContext[T]) bool) *ImageColumnResolvable[T] {
	util.SetFieldValue(&icr.RoundedBool, fn)
	return icr
}

func (tcr *ImageColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ImageColumnResolvable[T], *ImageColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.ImageColumnResolver, tcr,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY

func (tcr *ImageColumnResolvable[T]) State(value string) *ImageColumnResolvable[T] {
	tcr.StateCallbackFn = func(val string, ctx *context.TableCellContext[T]) string {
		return value
	}
	return tcr
}

func (tcr *ImageColumnResolvable[T]) StateFn(fn func(value string, ctx *context.TableCellContext[T]) string) *ImageColumnResolvable[T] {
	tcr.StateCallbackFn = fn
	return tcr
}

func (tcr *ImageColumnResolvable[T]) CellAttributes(attrs templ.Attributes) *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) CellAttributesFn(fn func(ctx *context.TableCellContext[T]) templ.Attributes) *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) Label(label string) *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) LabelFn(fn func(ctx *context.ColumnContext) string) *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) Sortable() *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) SortableFn(fn func(ctx *context.ColumnContext) bool) *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) Searchable() *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) SearchableFn(fn func(ctx *context.ColumnContext) bool) *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, fn)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) GormSortQuery(fn func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *ImageColumnResolvable[T] {
	tcr.GormSortQueryFn = fn
	return tcr
}

func (tcr *ImageColumnResolvable[T]) GormSearchQuery(fn func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *ImageColumnResolvable[T] {
	tcr.GormSearchQueryFn = fn
	return tcr
}

func (tcr *ImageColumnResolvable[T]) ArraySortQuery(fn func(items []T, ctx *context.ColumnSortQueryContext) []T) *ImageColumnResolvable[T] {
	tcr.ArraySortQueryFn = fn
	return tcr
}

func (tcr *ImageColumnResolvable[T]) ArraySearchQuery(fn func(items []T, ctx *context.ColumnSearchQueryContext) []T) *ImageColumnResolvable[T] {
	tcr.ArraySearchQueryFn = fn
	return tcr
}

func (tcr *ImageColumnResolvable[T]) ApiSortQuery(fn func(params map[string]string, ctx *context.ColumnSortQueryContext)) *ImageColumnResolvable[T] {
	tcr.ApiSortQueryFn = fn
	return tcr
}

func (tcr *ImageColumnResolvable[T]) ApiSearchQuery(fn func(params map[string]string, ctx *context.ColumnSearchQueryContext)) *ImageColumnResolvable[T] {
	tcr.ApiSearchQueryFn = fn
	return tcr
}

// END GENERATED METHODS
