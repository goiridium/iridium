package column

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

// ColumnResolvable is the backend-neutral base column type.
type ColumnResolvable[T core.Model] struct {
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
	NumericBool         bool
}

func NewColumnResolvable[T core.Model](key string) *ColumnResolvable[T] {
	RegisterColumnResolvers[T]()
	RegisterColumnCellResolvers[T]()
	col := &ColumnResolvable[T]{
		Key:      key,
		LabelStr: tools.Resolvable[*ctxDriver.Column, string]{StaticValue: key, IsStatic: true},
	}

	return col
}

func (c *ColumnResolvable[T]) CellAttributes(attributes templ.Attributes) *ColumnResolvable[T] {
	tools.SetFieldValue(&c.CellAttributesMap, attributes)
	return c
}

func (c *ColumnResolvable[T]) CellAttributesFn(fn func(ctx *ctxDriver.TableCell[T]) templ.Attributes) *ColumnResolvable[T] {
	tools.SetFieldValue(&c.CellAttributesMap, fn)
	return c
}

// CellTooltip sets explanatory text shown when a cell in this column is hovered or focused.
func (c *ColumnResolvable[T]) CellTooltip(tooltip string) *ColumnResolvable[T] {
	tools.SetFieldValue(&c.CellTooltipStr, tooltip)
	return c
}

// CellTooltipFn resolves explanatory text for each cell in this column.
func (c *ColumnResolvable[T]) CellTooltipFn(fn func(ctx *ctxDriver.TableCell[T]) string) *ColumnResolvable[T] {
	tools.SetFieldValue(&c.CellTooltipStr, fn)
	return c
}

func (tcr *ColumnResolvable[T]) GetKey() string {
	return tcr.Key
}

// IsHidden is a static interface stub and always false for resolvable columns.
// The per-request hide decision is made by ShouldHide(ctx).
func (tcr *ColumnResolvable[T]) IsHidden() bool {
	return false
}

func (tcr *ColumnResolvable[T]) ShouldHide(ctx *ctxDriver.Column) bool {
	return tcr.HiddenBool.Get(ctx)
}

func (tcr *ColumnResolvable[T]) Tooltip(tooltip string) *ColumnResolvable[T] {
	tools.SetFieldValue(&tcr.TooltipStr, tooltip)
	return tcr
}

func (tcr *ColumnResolvable[T]) TooltipFn(fn func(ctx *ctxDriver.Column) string) *ColumnResolvable[T] {
	tools.SetFieldValue(&tcr.TooltipStr, fn)
	return tcr
}

// Toggleable makes this column user-togglable in the column visibility UI.
func (tcr *ColumnResolvable[T]) Toggleable(on ...bool) *ColumnResolvable[T] {
	tcr.ToggleableBool = len(on) == 0 || on[0]
	return tcr
}

// HiddenByDefault makes this column hidden by default in the column visibility UI (implies Toggleable).
// HiddenByDefault(false) shows it by default and leaves Toggleable as it is.
func (tcr *ColumnResolvable[T]) HiddenByDefault(on ...bool) *ColumnResolvable[T] {
	if len(on) > 0 && !on[0] {
		tcr.HiddenByDefaultBool = false
		return tcr
	}
	tcr.ToggleableBool = true
	tcr.HiddenByDefaultBool = true
	return tcr
}

// Resizable lets the user drag this column's right edge to change its width.
// Widths are applied client-side and persisted in the URL so they survive a
// reload.
func (tcr *ColumnResolvable[T]) Resizable(on ...bool) *ColumnResolvable[T] {
	tcr.ResizableBool = len(on) == 0 || on[0]
	return tcr
}

// Exclude permanently hides this column server-side. It will never be sent to the frontend.
func (tcr *ColumnResolvable[T]) Exclude(on ...bool) *ColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, len(on) == 0 || on[0])
	return tcr
}

// ExcludeFn hides this column server-side when the provided callback returns true.
func (tcr *ColumnResolvable[T]) ExcludeFn(fn func(ctx *ctxDriver.Column) bool) *ColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, fn)
	return tcr
}

// Include makes the column visible after shared configuration has excluded it.
func (tcr *ColumnResolvable[T]) Include(on ...bool) *ColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, len(on) > 0 && !on[0])
	return tcr
}

// IncludeFn hides this column server-side when the provided callback returns false.
func (tcr *ColumnResolvable[T]) IncludeFn(fn func(ctx *ctxDriver.Column) bool) *ColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, func(ctx *ctxDriver.Column) bool {
		return !fn(ctx)
	})
	return tcr
}

func (rc *ColumnResolvable[T]) Resolve(ctx *ctxDriver.Column) *ColumnConcrete[T] {
	return registry.MustResolveConcreteWithContext[*ColumnResolvable[T], *ColumnConcrete[T], *ctxDriver.Column](
		ctx, resolvers.BaseColumnResolver, rc,
	)
}
