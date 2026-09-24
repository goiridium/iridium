package components

import (
	stdcontext "context"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/iridiumgo/iridium/bootstrap"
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
	return bootstrap.MustResolveTypedView(views.TextColumn, t)
}

// DisplayValue returns the cell text. Numeric columns group plain decimal
// values with the request locale's separators; anything else is shown as is.
func (t *TextColumnInstance[T]) DisplayValue(ctx stdcontext.Context) string {
	if !t.NumericBool {
		return t.ValueStr
	}
	return formatNumber(t.ValueStr, i18n.Locale(ctx))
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
		// The fraction is copied digit for digit so no precision is lost;
		// only the decimal separator is localised.
		out += decimalSeparator(printer) + fraction
	}
	return out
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
	formatted := printer.Sprintf("%.1f", 1.5)
	return strings.TrimSuffix(strings.TrimPrefix(formatted, "1"), "5")
}
