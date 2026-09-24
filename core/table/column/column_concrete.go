package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

type ColumnConcrete[T core.Model] struct {
	ColumnCellResolvable[T]
	Key                 string
	RelationshipNameStr string
	LabelStr            string
	TooltipStr          string
	SortableBool        bool
	SearchableBool      bool
	ToggleableBool      bool
	HiddenByDefaultBool bool
	ResizableBool       bool
	MaxTextWidthPxInt   int
	NumericBool         bool
	WidthStr            string
	ColumnAttributesMap templ.Attributes
}

func NewColumn[T core.Model](key string) *ColumnConcrete[T] {
	col := &ColumnConcrete[T]{
		Key:            key,
		LabelStr:       key,
		SortableBool:   true,
		SearchableBool: false,
		WidthStr:       "w-4",
	}

	return col
}

func (bc *ColumnConcrete[T]) GetKey() string {
	return bc.Key
}

func (bc *ColumnConcrete[T]) GetRelationshipName() string {
	return bc.RelationshipNameStr
}

func (bc *ColumnConcrete[T]) GetLabel() string {
	return bc.LabelStr
}

func (bc *ColumnConcrete[T]) GetTooltip() string {
	return bc.TooltipStr
}

func (bc *ColumnConcrete[T]) GetWidth() string {
	return bc.WidthStr
}

func (bc *ColumnConcrete[T]) GetAttributes() templ.Attributes {
	return bc.ColumnAttributesMap
}

func (bc *ColumnConcrete[T]) IsSearchable() bool {
	return bc.SearchableBool
}

func (bc *ColumnConcrete[T]) IsToggleable() bool {
	return bc.ToggleableBool
}

func (bc *ColumnConcrete[T]) IsHiddenByDefault() bool {
	return bc.HiddenByDefaultBool
}

func (bc *ColumnConcrete[T]) IsSortable() bool {
	return bc.SortableBool
}

func (bc *ColumnConcrete[T]) IsResizable() bool {
	return bc.ResizableBool
}

func (bc *ColumnConcrete[T]) GetMaxTextWidth() int {
	return bc.MaxTextWidthPxInt
}

// IsNumeric reports whether the column holds numbers, which are right-aligned
// with tabular figures so digits line up down the column.
func (bc *ColumnConcrete[T]) IsNumeric() bool {
	return bc.NumericBool
}

// Resolver

func (bc *ColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) *ColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnConcrete[T], *ColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.BaseColumnResolver, bc,
	)
}
