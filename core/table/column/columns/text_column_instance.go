package columns

import (
	stdcontext "context"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/i18n"
)

type TextColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	TextColumnCellConcrete
}

func (t *TextColumnInstance[T]) Component() templ.Component {
	return instanceView(views.TextColumn, t, (*TextColumnInstance[T]).cell)
}

// cell returns the column's cell, as a text column's view renders it.
func (t *TextColumnInstance[T]) cell() *TextCell {
	return &TextCell{Cell: t.Cell(), TextColumnCellConcrete: t.TextColumnCellConcrete}
}

func (t *TextColumnInstance[T]) DisplayValue(ctx stdcontext.Context) string {
	return t.cell().DisplayValue(ctx)
}

// TextCell is a text column's resolved cell, as its view renders it.
type TextCell struct {
	column.Cell
	TextColumnCellConcrete
}

// DisplayValue returns the cell text as the column formats it: the label of
// an option (Options), the word for a model's bool in the request's language,
// a date (Date, DateTime), an amount of money (Money) or, on a Numeric column,
// a number with the request locale's separators, with Prefix and Suffix around
// it. The items of a list are formatted so one by one, and joined. Limit cuts
// the whole text. An empty value or list, or one of nothing but spaces and
// invisible characters, shows the column's Placeholder.
func (t *TextCell) DisplayValue(ctx stdcontext.Context) string {
	text, _ := t.displayValue(ctx)
	return text
}

// GetCellAttributes returns the attributes of the cell's <td>. A click copies
// the text the cell shows, whole when Limit cut it, and not the Placeholder of
// an empty one.
func (t *TextCell) GetCellAttributes(contexts ...stdcontext.Context) templ.Attributes {
	cell := t.Cell
	if cell.ClickToCopyBool && len(contexts) > 0 {
		cell.ValueStr, _ = t.wholeText(contexts[0])
	}
	return cell.GetCellAttributes(contexts...)
}

// FullValue returns the whole text of a cell that Limit cut, for its title,
// and "" for a cell shown whole.
func (t *TextCell) FullValue(ctx stdcontext.Context) string {
	_, full := t.displayValue(ctx)
	return full
}

// displayValue returns the cell's text as shown, and the whole text when Limit
// cut it.
func (t *TextCell) displayValue(ctx stdcontext.Context) (text, full string) {
	whole, ok := t.wholeText(ctx)
	if !ok {
		return t.Format.PlaceholderStr, ""
	}
	if t.Format.LimitInt > 0 {
		if cut, ok := format.Limit(whole, t.Format.LimitInt); ok {
			return cut, whole
		}
	}
	return whole, ""
}

// wholeText returns the cell's text before Limit cuts it, and false for an
// empty cell.
func (t *TextCell) wholeText(ctx stdcontext.Context) (string, bool) {
	if len(t.ValuesArr) == 0 {
		return formattedValue(t.ValueStr, t.NumericBool, t.Format, ctx)
	}
	items := t.Format.Shown(t.ValuesArr)
	for i, item := range items {
		items[i], _ = formattedValue(item, t.NumericBool, t.Format, ctx)
	}
	return format.JoinList(items), len(items) > 0
}

// formattedValue returns a value as the column formats it, and false for one
// that shows nothing.
func formattedValue(value string, numeric bool, f TextFormat, ctx stdcontext.Context) (string, bool) {
	label, labelled := f.Label(ctx, value)
	switch {
	case labelled:
		value = label
	case format.IsBlank(value):
		return "", false
	case f.DateLayout != "" && f.DateOnlyBool:
		value = format.Date(value, f.DateLayout, config.From(ctx).GetLocation())
	case f.DateLayout != "":
		value = format.Time(value, f.DateLayout, config.From(ctx).GetLocation())
	case f.CurrencyStr != "":
		value = format.Money(value, f.CurrencyStr, i18n.Locale(ctx))
	case numeric:
		value = format.Number(value, i18n.Locale(ctx))
	}
	return format.Affix(f.PrefixStr, value, f.SuffixStr), true
}
