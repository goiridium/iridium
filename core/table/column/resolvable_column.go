package column

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"gorm.io/gorm"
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
	AttributesFunc util.Resolvable[context.TableCellContext[M, T], templ.Attributes]
}

func NewResolvableColumn[M any, T any](key string) *ResolvableColumn[M, T] {
	col := &ResolvableColumn[M, T]{
		Key:   key,
		Label: util.Resolvable[context.ColumnContext, string]{StaticValue: key, IsStatic: true},
		SortQuery: func(query *gorm.DB, ctx context.ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQuery: func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}

	col.WrapStateFunction()

	return col
}

func (c *ResolvableColumn[M, T]) WrapStateFunction() {
	c.ProcessValue = func(model M, rawValue any, columnCtx context.ColumnContext) any {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: columnCtx,
				Model:         model,
				Value:         typedValue,
			}

			if c.StateFunc != nil {
				return c.StateFunc(typedContext)
			}
		}
		return rawValue
	}
}

func (c *ResolvableColumn[M, T]) GetCellAttributes() {
	c.CellAttributes = func(model M, rawValue any, columnCtx context.ColumnContext) templ.Attributes {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: columnCtx,
				Model:         model,
				Value:         typedValue,
			}

			if c.AttributesFunc.Get(typedContext) != nil {
				return c.AttributesFunc.Get(typedContext)
			}
		}
		return templ.Attributes{}
	}
}

func (c *ResolvableColumn[M, T]) SetState(stateFunc func(ctx *context.TableCellContext[M, T]) T) *ResolvableColumn[M, T] {
	c.StateFunc = stateFunc
	return c
}

func (c *ResolvableColumn[M, T]) SetCellAttributes(attributesFunc util.Resolvable[context.TableCellContext[M, T], templ.Attributes]) *ResolvableColumn[M, T] {
	c.AttributesFunc = attributesFunc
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
