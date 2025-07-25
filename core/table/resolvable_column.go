package table

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"
	"iridium/core/context"
	"iridium/core/util"
)

// M => Model, T => Column data type
type ResolvableColumn[M any, T any] struct {
	Key         string
	Label       util.Resolvable[context.ColumnContext, string]
	Hidden      util.Resolvable[context.ColumnContext, bool]
	Sortable    util.Resolvable[context.ColumnContext, bool]
	SortQuery   func(query *gorm.DB, ctx context.ColumnSortQueryContext)
	Searchable  util.Resolvable[context.ColumnContext, bool]
	SearchQuery func(query *gorm.DB, ctx context.ColumnSearchQueryContext)
	Attributes  util.Resolvable[context.ColumnContext, templ.Attributes]
	Cell        ResolvableCell[M, T]
}

type ResolvableCell[M any, T any] struct {
	State      func(cellContext *context.TableCellContext[M]) T
	Attributes util.Resolvable[context.TableCellContext[M], templ.Attributes]
}

func NewResolveableColumn[M any, T any](key string) *ResolvableColumn[M, T] {
	return &ResolvableColumn[M, T]{
		Key: key,
	}
}

func (rc *ResolvableColumn[M, T]) Resolve(context *context.ColumnContext) ConcreteColumn {
	return ConcreteColumn{
		Key:         rc.Key,
		Label:       rc.Label.Get(context),
		Sortable:    rc.Sortable.Get(context),
		SortQuery:   rc.SortQuery,
		Searchable:  rc.Searchable.Get(context),
		SearchQuery: rc.SearchQuery,
		Width:       "w-4",
	}
}

func (rc *ResolvableColumn[M, T]) GetKey() string {
	return rc.Key
}

func (rc *ResolvableColumn[M, T]) IsHidden(context *context.ColumnContext) bool {
	return rc.Hidden.Get(context)
}

func (rc *ResolvableColumn[M, T]) GetStateCallback() func(context *context.TableCellContext[M]) T {
	return rc.Cell.State
}

//func (rc *ResolvableColumn[M,T]) GetColumnList() {
//
//}
