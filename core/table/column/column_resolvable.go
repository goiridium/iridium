package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/tools"
)

// ColumnResolvable is the base column type that every concrete column
// (TextColumn, BadgeColumn, IconColumn, etc.) embeds.  Defining a column
// connects three things to the table:
//
//   - A KEY into the model.  Most columns use a field name on T directly
//     (e.g. "Name").  For nested or array values use Iridium's path
//     syntax — "Nested[0].Whatever" reads index 0 of a Nested slice.
//   - A LABEL shown in the column header (defaults to the key).
//   - Optional sort/search support via Sortable / Searchable, with
//     driver-specific query callbacks (SortQueryUsing / SearchQueryUsing).
//
// The two type parameters SearchQuery and SortQuery are driver-typed
// callback signatures.  They differ between the GORM driver (which
// receives a *gorm.DB to chain ordering/where clauses onto) and the
// in-memory slice driver (which receives a (a, b *T) bool comparator).
// The driver picks the matching callback at list-query time.
type ColumnResolvable[T core.Model, SearchQuery any, SortQuery any] struct {
	ColumnCellResolvable[T]
	Key                 string
	RelationshipNameStr string
	LabelStr            tools.Resolvable[*ctxDriver.Column, string]
	HiddenBool          tools.Resolvable[*ctxDriver.Column, bool]
	SortableBool        tools.Resolvable[*ctxDriver.Column, bool]
	SearchableBool      tools.Resolvable[*ctxDriver.Column, bool]
	ToggleableBool      bool
	HiddenByDefaultBool bool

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

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) ShouldHide(ctx *ctxDriver.Column) bool {
	return tcr.HiddenBool.Get(ctx)
}

// Toggleable makes this column user-togglable in the column visibility UI.
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) Toggleable() *ColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.ToggleableBool = true
	return tcr
}

// HiddenByDefault makes this column hidden by default in the column visibility UI (implies Toggleable).
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) HiddenByDefault() *ColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.ToggleableBool = true
	tcr.HiddenByDefaultBool = true
	return tcr
}

// Exclude permanently hides this column server-side. It will never be sent to the frontend.
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) Exclude() *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.HiddenBool, true)
	return tcr
}

// ExcludeFn hides this column server-side when the provided callback returns true.
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) ExcludeFn(fn func(ctx *ctxDriver.Column) bool) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.HiddenBool, fn)
	return tcr
}

// IncludeFn hides this column server-side when the provided callback returns false.
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) IncludeFn(fn func(ctx *ctxDriver.Column) bool) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.HiddenBool, func(ctx *ctxDriver.Column) bool {
		return !fn(ctx)
	})
	return tcr
}

func (rc *ColumnResolvable[T, SearchQuery, SortQuery]) Resolve(ctx *ctxDriver.Column) *ColumConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnResolvable[T, SearchQuery, SortQuery], *ColumConcrete[T], *ctxDriver.Column](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
