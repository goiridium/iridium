package components

import (
	stdcontext "context"
	"strconv"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/i18n"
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
	return displayValue(t.ValueStr, t.NumericBool, ctx)
}

// TextCell is a text column's resolved cell, as its view renders it.
type TextCell struct {
	column.Cell
	TextColumnCellConcrete
}

// DisplayValue returns the cell text. Numeric columns group plain decimal
// values with the request locale's separators; anything else is shown as is.
func (t *TextCell) DisplayValue(ctx stdcontext.Context) string {
	return displayValue(t.ValueStr, t.NumericBool, ctx)
}

func displayValue(value string, numeric bool, ctx stdcontext.Context) string {
	if !numeric {
		return value
	}
	return formatNumber(value, i18n.Locale(ctx))
}

func formatNumber(value, locale string) string {
	trimmed := strings.TrimSpace(value)
	sign, unsigned := "", trimmed
	if strings.HasPrefix(unsigned, "-") {
		sign, unsigned = "-", unsigned[1:]
	}
	whole, fraction, hasFraction := strings.Cut(unsigned, ".")
	if !isDigits(whole) || (hasFraction && !isDigits(fraction)) {
		return value
	}
	n, err := strconv.ParseUint(whole, 10, 64)
	if err != nil {
		return value
	}
	tag, err := language.Parse(locale)
	if err != nil {
		tag = language.English
	}
	printer := message.NewPrinter(tag)
	out := sign + printer.Sprintf("%d", n)
	if hasFraction {
		// The fraction is converted digit by digit so no precision is lost;
		// the separator and digits follow the locale (Arabic uses its own
		// digits, so Latin fraction digits would misread as a different number).
		out += decimalSeparator(printer) + localDigits(printer, fraction)
	}
	return out
}

func localDigits(printer *message.Printer, digits string) string {
	var b strings.Builder
	for _, r := range digits {
		b.WriteString(printer.Sprintf("%d", r-'0'))
	}
	return b.String()
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func decimalSeparator(printer *message.Printer) string {
	// Whatever sits between the digits of a localised 1.5, whichever digits
	// the locale uses.
	return strings.TrimFunc(printer.Sprintf("%.1f", 1.5), unicode.IsDigit)
}
