package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/tools"
)

type ColumnResolvable[T core.Model, SearchQuery any, SortQuery any] struct {
	ColumnCellResolvable[T]
	Key                 string
	RelationshipNameStr string
	LabelStr            tools.Resolvable[*ctxDriver.Column, string]
	HiddenBool          tools.Resolvable[*ctxDriver.Column, bool]
	SortableBool        tools.Resolvable[*ctxDriver.Column, bool]
	SearchableBool      tools.Resolvable[*ctxDriver.Column, bool]

	// Driver-specific query functions
	SearchQueryFn              SearchQuery
	UsingCustomSearchQueryBool bool
	SortQueryFn                SortQuery
	UsingCustomSortQueryBool   bool
}

func NewResolvableColumn[T core.Model, SearchQuery any, SortQuery any](key string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	col := &ColumnResolvable[T, SearchQuery, SortQuery]{
		Key:      key,
		LabelStr: tools.Resolvable[*ctxDriver.Column, string]{StaticValue: key, IsStatic: true},
	}

	return col
}

func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellAttributes(attributes templ.Attributes) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&c.CellAttributesMap, attributes)
	return c
}

func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellAttributesFn(fn func(ctx *ctxDriver.TypedColumn[T]) templ.Attributes) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&c.CellAttributesMap, fn)
	return c
}

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) GetKey() string {
	return tcr.Key
}

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) IsHidden() bool {
	return false
}

func (rc *ColumnResolvable[T, SearchQuery, SortQuery]) Resolve(ctx *ctxDriver.Column) *ColumConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnResolvable[T, SearchQuery, SortQuery], *ColumConcrete[T], *ctxDriver.Column](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
