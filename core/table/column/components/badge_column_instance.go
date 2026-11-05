package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/internal/format"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
)

type BadgeColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	BadgeColumnCellConcrete
}

func (b *BadgeColumnInstance[T]) GetBadgeClasses() string {
	return b.BadgeColumnCellConcrete.GetBadgeClasses()
}

func (b *BadgeColumnInstance[T]) GetCustomStyle() string {
	return b.BadgeColumnCellConcrete.GetCustomStyle()
}

// BadgeCell is a badge column's resolved cell, as its view renders it.
type BadgeCell struct {
	column.Cell
	BadgeColumnCellConcrete
}

func (b *BadgeColumnCellConcrete) GetBadgeClasses() string {
	if b.VariantStr == "" {
		return string(config.BadgePrimary)
	}
	return string(b.VariantStr)
}

// GetCustomStyle returns the badge's inline style. CustomColor may be a bare
// colour ("#ff0000"), which paints the badge, or a CSS declaration list. Either
// way, an opaque hex background without an explicit text colour gets black or
// white text, whichever reads better on it; any other background keeps the
// badge's own text colour.
func (b *BadgeColumnCellConcrete) GetCustomStyle() string {
	return format.BadgeStyle(b.CustomColorStr)
}

func (b *BadgeColumnInstance[T]) Component() templ.Component {
	return instanceView(views.BadgeColumn, b, (*BadgeColumnInstance[T]).cell)
}

// cell returns the column's cell, as a badge column's view renders it.
func (b *BadgeColumnInstance[T]) cell() *BadgeCell {
	return &BadgeCell{Cell: b.Cell(), BadgeColumnCellConcrete: b.BadgeColumnCellConcrete}
}
