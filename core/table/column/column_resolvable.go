package column

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

// M => Model, T => IColumn data type
type ColumnResolvable[T any] struct {
	Key               string
	LabelStr          util.Resolvable[*context.ColumnContext, string]
	HiddenBool        util.Resolvable[*context.ColumnContext, bool]
	SortableBool      util.Resolvable[*context.ColumnContext, bool]
	SortQueryFn       func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	SearchableBool    util.Resolvable[*context.ColumnContext, bool]
	SearchQueryFn     func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	CellAttributesMap util.Resolvable[*context.TypedColumnContext[T], templ.Attributes]
}

func NewResolvableColumn[T any](key string) *ColumnResolvable[T] {
	col := &ColumnResolvable[T]{
		Key:      key,
		LabelStr: util.Resolvable[*context.ColumnContext, string]{StaticValue: key, IsStatic: true},
		SortQueryFn: func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQueryFn: func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}

	// col.WrapStateFunction()

	return col
}

func (c *ColumnResolvable[T]) CellAttributes(attributes templ.Attributes) *ColumnResolvable[T] {
	util.SetFieldValue(&c.CellAttributesMap, attributes)
	return c
}

func (c *ColumnResolvable[T]) CellAttributesFn(fn func(ctx *context.TypedColumnContext[T]) templ.Attributes) *ColumnResolvable[T] {
	util.SetFieldValue(&c.CellAttributesMap, fn)
	return c
}

// func (c *ColumnResolvable[M, T]) WrapStateFunction() {
// 	c.ProcessValueFn = func(model M, rawValue any, columnCtx *context.ColumnContext) any {
// 		if typedValue, ok := rawValue.(T); ok {
// 			typedContext := &context.TableCellContext[M, T]{
// 				ColumnContext: *columnCtx,
// 				Model:         model,
// 				Value:         typedValue,
// 			}
//
// 			if c.StateFn != nil {
// 				return c.StateFn(typedContext)
// 			}
// 		}
// 		return rawValue
// 	}
// }

func (rc *ColumnResolvable[M]) Resolve(ctx *context.ColumnContext) *ColumConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ColumnResolvable[M], *ColumConcrete, *context.ColumnContext](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
