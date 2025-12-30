package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/util"
)

type ColumnResolvable[T core.Model, SearchQuery any, SortQuery any] struct {
	ColumnCellResolvable[T]
	Key            string
	LabelStr       util.Resolvable[*ctxDriver.ColumnContext, string]
	HiddenBool     util.Resolvable[*ctxDriver.ColumnContext, bool]
	SortableBool   util.Resolvable[*ctxDriver.ColumnContext, bool]
	SearchableBool util.Resolvable[*ctxDriver.ColumnContext, bool]

	// Driver-specific query functions
	SearchQueryFn              SearchQuery
	UsingCustomSearchQueryBool bool
	SortQueryFn                SortQuery
	UsingCustomSortQueryBool   bool
}

func NewResolvableColumn[T core.Model, SearchQuery any, SortQuery any](key string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	col := &ColumnResolvable[T, SearchQuery, SortQuery]{
		Key:      key,
		LabelStr: util.Resolvable[*ctxDriver.ColumnContext, string]{StaticValue: key, IsStatic: true},
	}

	return col
}

func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellAttributes(attributes templ.Attributes) *ColumnResolvable[T, SearchQuery, SortQuery] {
	util.SetFieldValue(&c.CellAttributesMap, attributes)
	return c
}

func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellAttributesFn(fn func(ctx *ctxDriver.TypedColumnContext[T]) templ.Attributes) *ColumnResolvable[T, SearchQuery, SortQuery] {
	util.SetFieldValue(&c.CellAttributesMap, fn)
	return c
}

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) GetKey() string {
	return tcr.Key
}

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) IsHidden() bool {
	return false
}

func (rc *ColumnResolvable[T, SearchQuery, SortQuery]) Resolve(ctx *ctxDriver.ColumnContext) *ColumConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnResolvable[T, SearchQuery, SortQuery], *ColumConcrete[T], *ctxDriver.ColumnContext](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
