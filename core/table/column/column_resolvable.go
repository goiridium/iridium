package column

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type ColumnResolvable[T core.Model] struct {
	ColumnCellResolvable[T]
	Key            string
	LabelStr       util.Resolvable[*context.ColumnContext, string]
	HiddenBool     util.Resolvable[*context.ColumnContext, bool]
	SortableBool   util.Resolvable[*context.ColumnContext, bool]
	SearchableBool util.Resolvable[*context.ColumnContext, bool]

	// Driver-specific query functions
	GormSortQueryFn    func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	GormSearchQueryFn  func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	ArraySortQueryFn   func(items []T, ctx *context.ColumnSortQueryContext) []T
	ArraySearchQueryFn func(items []T, ctx *context.ColumnSearchQueryContext) []T
	ApiSortQueryFn     func(params map[string]string, ctx *context.ColumnSortQueryContext)
	ApiSearchQueryFn   func(params map[string]string, ctx *context.ColumnSearchQueryContext)
}

func NewResolvableColumn[T core.Model](key string) *ColumnResolvable[T] {
	col := &ColumnResolvable[T]{
		Key:      key,
		LabelStr: util.Resolvable[*context.ColumnContext, string]{StaticValue: key, IsStatic: true},
	}

	// Set default GORM queries
	col.GormSortQueryFn = func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
		query.Order(ctx.Name + " " + ctx.Value.String())
	}
	col.GormSearchQueryFn = func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
		query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
	}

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

// Driver-specific query setters
func (c *ColumnResolvable[T]) GormSortQuery(fn func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *ColumnResolvable[T] {
	c.GormSortQueryFn = fn
	return c
}

func (c *ColumnResolvable[T]) GormSearchQuery(fn func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *ColumnResolvable[T] {
	c.GormSearchQueryFn = fn
	return c
}

func (c *ColumnResolvable[T]) ArraySortQuery(fn func(items []T, ctx *context.ColumnSortQueryContext) []T) *ColumnResolvable[T] {
	c.ArraySortQueryFn = fn
	return c
}

func (c *ColumnResolvable[T]) ArraySearchQuery(fn func(items []T, ctx *context.ColumnSearchQueryContext) []T) *ColumnResolvable[T] {
	c.ArraySearchQueryFn = fn
	return c
}

func (c *ColumnResolvable[T]) ApiSortQuery(fn func(params map[string]string, ctx *context.ColumnSortQueryContext)) *ColumnResolvable[T] {
	c.ApiSortQueryFn = fn
	return c
}

func (c *ColumnResolvable[T]) ApiSearchQuery(fn func(params map[string]string, ctx *context.ColumnSearchQueryContext)) *ColumnResolvable[T] {
	c.ApiSearchQueryFn = fn
	return c
}

func (tcr *ColumnResolvable[T]) GetKey() string {
	return tcr.Key
}

func (tcr *ColumnResolvable[T]) IsHidden() bool {
	return false
}

func (rc *ColumnResolvable[T]) Resolve(ctx *context.ColumnContext) *ColumConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnResolvable[T], *ColumConcrete[T], *context.ColumnContext](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
