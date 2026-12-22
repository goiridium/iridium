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
	text, _ := displayValue(t.ValueStr, t.NumericBool, t.Format, ctx)
	return text
}

// TextCell is a text column's resolved cell, as its view renders it.
type TextCell struct {
	column.Cell
	TextColumnCellConcrete
}

// DisplayValue returns the cell text as the column formats it: the label of
// an option (Options), the word for a model's bool in the request's language,
// a date (Date, DateTime), an amount of money (Money) or, on a Numeric column,
// a number with the request locale's separators; then Prefix and Suffix around
// it, and Limit's cut. An empty value shows the column's Placeholder.
func (t *TextCell) DisplayValue(ctx stdcontext.Context) string {
	text, _ := displayValue(t.ValueStr, t.NumericBool, t.Format, ctx)
	return text
}

// GetCellAttributes returns the attributes of the cell's <td>.
func (t *TextCell) GetCellAttributes(contexts ...stdcontext.Context) templ.Attributes {
	return labelledCellAttributes(t.Cell, t.Format.Labels, contexts)
}

// FullValue returns the whole text of a cell that Limit cut, for its title,
// and "" for a cell shown whole.
func (t *TextCell) FullValue(ctx stdcontext.Context) string {
	_, full := displayValue(t.ValueStr, t.NumericBool, t.Format, ctx)
	return full
}

// displayValue returns a cell's text as shown, and the whole text when Limit
// cut it.
func displayValue(value string, numeric bool, f TextFormat, ctx stdcontext.Context) (text, full string) {
	label, labelled := f.Label(ctx, value)
	switch {
	case labelled:
		value = label
	case value == "":
		return f.PlaceholderStr, ""
	case f.DateLayout != "" && f.DateOnlyBool:
		value = format.Date(value, f.DateLayout, config.From(ctx).GetLocation())
	case f.DateLayout != "":
		value = format.Time(value, f.DateLayout, config.From(ctx).GetLocation())
	case f.CurrencyStr != "":
		value = format.Money(value, f.CurrencyStr, i18n.Locale(ctx))
	case numeric:
		value = format.Number(value, i18n.Locale(ctx))
	}
	value = f.PrefixStr + value + f.SuffixStr
	if f.LimitInt > 0 {
		if cut, ok := format.Limit(value, f.LimitInt); ok {
			return cut, value
		}
	}
	return value, ""
}
