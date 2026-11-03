package components

import (
	"strings"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/tools"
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
	return badgeCustomStyle(b.CustomColorStr)
}

func badgeCustomStyle(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if !strings.Contains(value, ":") {
		style := "background-color: " + value + "; border-color: " + value + ";"
		if textColor, ok := tools.OpaqueContrastTextColor(value); ok {
			style += " color: " + textColor + ";"
		}
		return style
	}

	background := ""
	for _, declaration := range strings.Split(value, ";") {
		property, propertyValue, ok := strings.Cut(declaration, ":")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(property)) {
		case "color":
			return value
		case "background", "background-color":
			background = strings.TrimSpace(propertyValue)
		}
	}
	textColor, ok := tools.OpaqueContrastTextColor(background)
	if !strings.HasPrefix(background, "#") || !ok {
		return value
	}
	return strings.TrimRight(value, "; ") + "; color: " + textColor + ";"
}

func (b *BadgeColumnInstance[T]) Component() templ.Component {
	return instanceView(views.BadgeColumn, b, (*BadgeColumnInstance[T]).cell)
}

// cell returns the column's cell, as a badge column's view renders it.
func (b *BadgeColumnInstance[T]) cell() *BadgeCell {
	return &BadgeCell{Cell: b.Cell(), BadgeColumnCellConcrete: b.BadgeColumnCellConcrete}
}
