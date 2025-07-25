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

	// Type-erased functions that are set by the constructor
	ProcessValue   func(model M, rawValue any, columnCtx context.ColumnContext) any
	CellAttributes func(model M, rawValue any, columnCtx context.ColumnContext) templ.Attributes

	// Internal storage for the typed functions (private)
	StateFunc      func(ctx *context.TableCellContext[M, T]) T
	attributesFunc util.Resolvable[context.TableCellContext[M, T], templ.Attributes]
}

func NewResolvableColumn[M any, T any](key string) *ResolvableColumn[M, T] {
	col := &ResolvableColumn[M, T]{
		Key: key,
	}

	col.ProcessValue = func(model M, rawValue any, columnCtx context.ColumnContext) any {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: columnCtx,
				Model:         model,
				Value:         typedValue,
			}

			if col.StateFunc != nil {
				return col.StateFunc(typedContext)
			}
		}
		return rawValue
	}

	col.CellAttributes = func(model M, rawValue any, columnCtx context.ColumnContext) templ.Attributes {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: columnCtx,
				Model:         model,
				Value:         typedValue,
			}

			if col.attributesFunc.Get(typedContext) != nil {
				return col.attributesFunc.Get(typedContext)
			}
		}
		return templ.Attributes{}
	}

	return col
}

func (c *ResolvableColumn[M, T]) SetState(stateFunc func(ctx *context.TableCellContext[M, T]) T) *ResolvableColumn[M, T] {
	c.StateFunc = stateFunc
	return c
}

func (c *ResolvableColumn[M, T]) SetCellAttributes(attributesFunc util.Resolvable[context.TableCellContext[M, T], templ.Attributes]) *ResolvableColumn[M, T] {
	c.attributesFunc = attributesFunc
	return c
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

func (rb *ResolvableColumn[M, T]) GetProcessValue() func(model M, rawValue any, columnCtx context.ColumnContext) any {
	return rb.ProcessValue
}

//func (rc *ResolvableColumn[M,T]) GetColumnList() {
//
//}
