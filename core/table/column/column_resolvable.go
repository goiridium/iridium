package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type ColumnResolvable[T core.Model, SearchQuery any, SortQuery any] struct {
	ColumnCellResolvable[T]
	Key            string
	LabelStr       util.Resolvable[*context.ColumnContext, string]
	HiddenBool     util.Resolvable[*context.ColumnContext, bool]
	SortableBool   util.Resolvable[*context.ColumnContext, bool]
	SearchableBool util.Resolvable[*context.ColumnContext, bool]

	// Driver-specific query functions
	SearchQueryFn              SearchQuery
	UsingCustomSearchQueryBool bool
	SortQueryFn                SortQuery
	UsingCustomSortQueryBool   bool
}

func NewResolvableColumn[T core.Model, SearchQuery any, SortQuery any](key string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	col := &ColumnResolvable[T, SearchQuery, SortQuery]{
		Key:      key,
		LabelStr: util.Resolvable[*context.ColumnContext, string]{StaticValue: key, IsStatic: true},
	}

	return col
}

func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellAttributes(attributes templ.Attributes) *ColumnResolvable[T, SearchQuery, SortQuery] {
	util.SetFieldValue(&c.CellAttributesMap, attributes)
	return c
}

func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellAttributesFn(fn func(ctx *context.TypedColumnContext[T]) templ.Attributes) *ColumnResolvable[T, SearchQuery, SortQuery] {
	util.SetFieldValue(&c.CellAttributesMap, fn)
	return c
}

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) GetKey() string {
	return tcr.Key
}

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) IsHidden() bool {
	return false
}

func (rc *ColumnResolvable[T, SearchQuery, SortQuery]) Resolve(ctx *context.ColumnContext) *ColumConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnResolvable[T, SearchQuery, SortQuery], *ColumConcrete[T], *context.ColumnContext](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
