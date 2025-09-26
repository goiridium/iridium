package column

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

// M => Model, T => IColumn data type
type ColumnResolvable[M any, T any] struct {
	Key            string
	LabelStr       util.Resolvable[*context.ColumnContext, string]
	HiddenBool     util.Resolvable[*context.ColumnContext, bool]
	SortableBool   util.Resolvable[*context.ColumnContext, bool]
	SortQueryFn    func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	SearchableBool util.Resolvable[*context.ColumnContext, bool]
	SearchQueryFn  func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	AttributesMap  util.Resolvable[*context.ColumnContext, templ.Attributes]

	// TypeStr-erased functions that are set by the constructor
	ProcessValueFn   func(model M, rawValue any, columnCtx *context.ColumnContext) any
	CellAttributesFn func(model M, rawValue any, columnCtx *context.ColumnContext) templ.Attributes

	// Internal storage for the typed functions (private)
	StateFn      func(ctx *context.TableCellContext[M, T]) T
	AttributesFn util.Resolvable[*context.TableCellContext[M, T], templ.Attributes]
}

func NewResolvableColumn[M any, T any](key string) *ColumnResolvable[M, T] {
	col := &ColumnResolvable[M, T]{
		Key:      key,
		LabelStr: util.Resolvable[*context.ColumnContext, string]{StaticValue: key, IsStatic: true},
		SortQueryFn: func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQueryFn: func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}

	col.WrapStateFunction()

	return col
}

func (c *ColumnResolvable[M, T]) WrapStateFunction() {
	c.ProcessValueFn = func(model M, rawValue any, columnCtx *context.ColumnContext) any {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: *columnCtx,
				Model:         model,
				Value:         typedValue,
			}

			if c.StateFn != nil {
				return c.StateFn(typedContext)
			}
		}
		return rawValue
	}
}

func (c *ColumnResolvable[M, T]) GetCellAttributes() {
	c.CellAttributesFn = func(model M, rawValue any, columnCtx *context.ColumnContext) templ.Attributes {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: *columnCtx,
				Model:         model,
				Value:         typedValue,
			}

			if c.AttributesFn.Get(typedContext) != nil {
				return c.AttributesFn.Get(typedContext)
			}
		}
		return templ.Attributes{}
	}
}

func (c *ColumnResolvable[M, T]) SetState(stateFunc func(ctx *context.TableCellContext[M, T]) T) *ColumnResolvable[M, T] {
	c.StateFn = stateFunc
	return c
}

func (c *ColumnResolvable[M, T]) SetCellAttributes(attributesFunc util.Resolvable[*context.TableCellContext[M, T], templ.Attributes]) *ColumnResolvable[M, T] {
	c.AttributesFn = attributesFunc
	return c
}

func (rc *ColumnResolvable[M, T]) Resolve(context *context.ColumnContext) ColumConcrete {
	return ColumConcrete{
		Key:            rc.Key,
		LabelStr:       rc.LabelStr.Get(context),
		SortableBool:   rc.SortableBool.Get(context),
		SortQueryFn:    rc.SortQueryFn,
		SearchableBool: rc.SearchableBool.Get(context),
		SearchQueryFn:  rc.SearchQueryFn,
		WidthStr:       "w-4",
	}
}

func (rc *ColumnResolvable[M, T]) GetKey() string {
	return rc.Key
}

func (rc *ColumnResolvable[M, T]) IsHidden(context *context.ColumnContext) bool {
	return rc.HiddenBool.Get(context)
}

func (rb *ColumnResolvable[M, T]) GetProcessValue() func(model M, rawValue any, columnCtx *context.ColumnContext) any {
	return rb.ProcessValueFn
}
