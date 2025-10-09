package components

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/util"
)

type ImageColumnResolvable[T any] struct {
	column.ColumnResolvable[T]
	PathStr     util.Resolvable[*context.TableCellContext[T], string]
	AltPathStr  util.Resolvable[*context.TableCellContext[T], string]
	RoundedBool util.Resolvable[*context.TableCellContext[T], bool]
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

// Inherited

func (tcr *ImageColumnResolvable[T]) Sortable() *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

func (tcr *ImageColumnResolvable[T]) Searchable() *ImageColumnResolvable[T] {
	util.SetFieldValue(&tcr.SearchableBool, true)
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

func (tcr *ImageColumnResolvable[T]) GetKey() string {
	return tcr.Key
}

func (tcr *ImageColumnResolvable[T]) IsHidden() bool {
	return false
}

func (tcr *ImageColumnResolvable[T]) Resolve(ctx *context.ColumnContext) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ImageColumnResolvable[T], *ImageColumnConcrete[T], *context.ColumnContext](
		ctx, resolvers.ImageColumnResolver, tcr,
	)
}
