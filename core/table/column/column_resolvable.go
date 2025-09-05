package column

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"gorm.io/gorm"
)

// M => Model, T => Column data type
type ResolvableColumn[M any, T any] struct {
	Key            string
	LabelStr       util.Resolvable[context.ColumnContext, string]
	HiddenBool     util.Resolvable[context.ColumnContext, bool]
	SortableBool   util.Resolvable[context.ColumnContext, bool]
	SortQueryFn    func(query *gorm.DB, ctx context.ColumnSortQueryContext)
	SearchableBool util.Resolvable[context.ColumnContext, bool]
	SearchQueryFn  func(query *gorm.DB, ctx context.ColumnSearchQueryContext)
	AttributesMap  util.Resolvable[context.ColumnContext, templ.Attributes]

	// TypeStr-erased functions that are set by the constructor
	ProcessValueFn   func(model M, rawValue any, columnCtx context.ColumnContext) any
	CellAttributesFn func(model M, rawValue any, columnCtx context.ColumnContext) templ.Attributes

	// Internal storage for the typed functions (private)
	StateFn      func(ctx *context.TableCellContext[M, T]) T
	AttributesFn util.Resolvable[context.TableCellContext[M, T], templ.Attributes]
}

func NewResolvableColumn[M any, T any](key string) *ResolvableColumn[M, T] {
	col := &ResolvableColumn[M, T]{
		Key:      key,
		LabelStr: util.Resolvable[context.ColumnContext, string]{StaticValue: key, IsStatic: true},
		SortQueryFn: func(query *gorm.DB, ctx context.ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQueryFn: func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}

	col.WrapStateFunction()

	return col
}

func (c *ResolvableColumn[M, T]) WrapStateFunction() {
	c.ProcessValueFn = func(model M, rawValue any, columnCtx context.ColumnContext) any {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: columnCtx,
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

func (c *ResolvableColumn[M, T]) GetCellAttributes() {
	c.CellAttributesFn = func(model M, rawValue any, columnCtx context.ColumnContext) templ.Attributes {
		if typedValue, ok := rawValue.(T); ok {
			typedContext := &context.TableCellContext[M, T]{
				ColumnContext: columnCtx,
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

func (c *ResolvableColumn[M, T]) SetState(stateFunc func(ctx *context.TableCellContext[M, T]) T) *ResolvableColumn[M, T] {
	c.StateFn = stateFunc
	return c
}

func (c *ResolvableColumn[M, T]) SetCellAttributes(attributesFunc util.Resolvable[context.TableCellContext[M, T], templ.Attributes]) *ResolvableColumn[M, T] {
	c.AttributesFn = attributesFunc
	return c
}

func (rc *ResolvableColumn[M, T]) Resolve(context *context.ColumnContext) ConcreteColumn {
	return ConcreteColumn{
		Key:            rc.Key,
		LabelStr:       rc.LabelStr.Get(context),
		SortableBool:   rc.SortableBool.Get(context),
		SortQueryFn:    rc.SortQueryFn,
		SearchableBool: rc.SearchableBool.Get(context),
		SearchQueryFn:  rc.SearchQueryFn,
		WidthStr:       "w-4",
	}
}

func (rc *ResolvableColumn[M, T]) GetKey() string {
	return rc.Key
}

func (rc *ResolvableColumn[M, T]) IsHidden(context *context.ColumnContext) bool {
	return rc.HiddenBool.Get(context)
}

func (rb *ResolvableColumn[M, T]) GetProcessValue() func(model M, rawValue any, columnCtx context.ColumnContext) any {
	return rb.ProcessValueFn
}
