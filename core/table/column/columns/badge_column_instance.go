package columns

import (
	stdcontext "context"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/goiridium/iridium/internal/viewname"
)

type BadgeColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	// BadgeColumnCellConcrete is the cell's badge, the first one of a list.
	BadgeColumnCellConcrete
	// BadgesArr are the badges of a list of several items.
	BadgesArr []CellBadge
}

func (b *BadgeColumnInstance[T]) GetBadgeClasses() string {
	return b.BadgeColumnCellConcrete.GetBadgeClasses()
}

func (b *BadgeColumnInstance[T]) GetCustomStyle() string {
	return b.BadgeColumnCellConcrete.GetCustomStyle()
}

// DisplayValue returns the badge's text; see BadgeCell's.
func (b *BadgeColumnInstance[T]) DisplayValue(ctx stdcontext.Context) string {
	return b.cell().DisplayValue(ctx)
}

// BadgeCell is a badge column's resolved cell, as its view renders it.
type BadgeCell struct {
	column.Cell
	// BadgeColumnCellConcrete is the cell's badge, the first one of a list.
	BadgeColumnCellConcrete
	// BadgesArr are the badges of a list of several items.
	BadgesArr []CellBadge
}

// CellBadge is one badge of a cell: its value and its style.
type CellBadge struct {
	ValueStr string
	BadgeColumnCellConcrete
}

// DisplayValue returns the badge's text: its value, or the label the column
// shows for it. An empty one shows no badge, and so does a value of nothing
// but spaces and invisible characters.
func (b *CellBadge) DisplayValue(ctx stdcontext.Context) string {
	if label, ok := b.Label(ctx, b.ValueStr); ok {
		return label
	}
	if format.IsBlank(b.ValueStr) {
		return ""
	}
	return b.ValueStr
}

// Badge returns the badge of a cell with one value.
func (b *BadgeCell) Badge() *CellBadge {
	return &CellBadge{ValueStr: b.ValueStr, BadgeColumnCellConcrete: b.BadgeColumnCellConcrete}
}

// DisplayValue returns the text of the cell's badge, or of a list's badges,
// joined.
func (b *BadgeCell) DisplayValue(ctx stdcontext.Context) string {
	if len(b.BadgesArr) == 0 {
		return b.Badge().DisplayValue(ctx)
	}
	texts := make([]string, len(b.BadgesArr))
	for i := range b.BadgesArr {
		texts[i] = b.BadgesArr[i].DisplayValue(ctx)
	}
	return format.JoinList(texts)
}

// GetCellAttributes returns the attributes of the cell's <td>. A click copies
// its badges' text.
func (b *BadgeCell) GetCellAttributes(contexts ...stdcontext.Context) templ.Attributes {
	cell := b.Cell
	if cell.ClickToCopyBool && len(contexts) > 0 {
		cell.ValueStr = b.DisplayValue(contexts[0])
	}
	return cell.GetCellAttributes(contexts...)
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
	return instanceView(viewname.BadgeColumn, b, (*BadgeColumnInstance[T]).cell)
}

// cell returns the column's cell, as a badge column's view renders it.
func (b *BadgeColumnInstance[T]) cell() *BadgeCell {
	return &BadgeCell{Cell: b.Cell(), BadgeColumnCellConcrete: b.BadgeColumnCellConcrete, BadgesArr: b.BadgesArr}
}
