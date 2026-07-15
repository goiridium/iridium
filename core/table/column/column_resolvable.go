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
// (TextColumn, BadgeColumn, IconColumn, etc.) embeds.
// SearchQuery and SortQuery are driver specific generics that are set by type-generation
// in order to allow different callbacks for say sorting or searching based on the driver itself.
// For example, a GORM driver will pass through a gorm.DB in these callbacks while a slice driver will pass a specific model pointer.
type ColumnResolvable[T core.Model, SearchQuery any, SortQuery any] struct {
	ColumnCellResolvable[T]
	Key                 string
	RelationshipNameStr string
	LabelStr            tools.Resolvable[*ctxDriver.Column, string]
	TooltipStr          tools.Resolvable[*ctxDriver.Column, string]
	HiddenBool          tools.Resolvable[*ctxDriver.Column, bool]
	SortableBool        tools.Resolvable[*ctxDriver.Column, bool]
	SearchableBool      tools.Resolvable[*ctxDriver.Column, bool]
	ToggleableBool      bool
	HiddenByDefaultBool bool
	ResizableBool       bool
	MaxTextWidthPxInt   int

	// Driver-specific query functions
	SearchQueryFn              SearchQuery
	UsingCustomSearchQueryBool bool
	SortQueryFn                SortQuery
	UsingCustomSortQueryBool   bool
}

func NewResolvableColumn[T core.Model, SearchQuery any, SortQuery any](key string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	RegisterColumnResolvers[T, SearchQuery, SortQuery]()
	RegisterColumnCellResolvers[T]()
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

// CellTooltip sets explanatory text shown when a cell in this column is hovered or focused.
func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellTooltip(tooltip string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&c.CellTooltipStr, tooltip)
	return c
}

// CellTooltipFn resolves explanatory text for each cell in this column.
func (c *ColumnResolvable[T, SearchQuery, SortQuery]) CellTooltipFn(fn func(ctx *ctxDriver.TableCell[T]) string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&c.CellTooltipStr, fn)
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

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) Tooltip(tooltip string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.TooltipStr, tooltip)
	return tcr
}

func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) TooltipFn(fn func(ctx *ctxDriver.Column) string) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.TooltipStr, fn)
	return tcr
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

// Resizable lets the user drag this column's right edge to change its width.
// Widths are applied client-side and persisted in the URL so they survive a
// reload.
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) Resizable() *ColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.ResizableBool = true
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

// Include makes the column visible after shared configuration has excluded it.
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) Include() *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.HiddenBool, false)
	return tcr
}

// IncludeFn hides this column server-side when the provided callback returns false.
func (tcr *ColumnResolvable[T, SearchQuery, SortQuery]) IncludeFn(fn func(ctx *ctxDriver.Column) bool) *ColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.HiddenBool, func(ctx *ctxDriver.Column) bool {
		return !fn(ctx)
	})
	return tcr
}

func (rc *ColumnResolvable[T, SearchQuery, SortQuery]) Resolve(ctx *ctxDriver.Column) *ColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnResolvable[T, SearchQuery, SortQuery], *ColumnConcrete[T], *ctxDriver.Column](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
