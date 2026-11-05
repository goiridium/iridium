package format

import (
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/currency"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Money shows a plain decimal value as an amount of the ISO 4217 currency
// code, with the locale's digits and separators and the currency's usual
// number of decimals ("1234.5", "USD" shows as $1,234.50 in English, and
// "CAD" as CA$1,234.50, or $1,234.50 in Canadian English). The symbol comes
// first in every locale. A value that isn't a plain decimal,
// or an unknown code, is returned as it is.
func Money(value, code, locale string) string {
	trimmed := strings.TrimSpace(value)
	if !isDecimal(trimmed) {
		return value
	}
	amount, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return value
	}
	unit, err := currency.ParseISO(strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return value
	}
	tag, err := language.Parse(locale)
	if err != nil {
		tag = language.English
	}
	formatted := message.NewPrinter(tag).Sprint(currency.Symbol(unit.Amount(amount)))
	symbol, number, ok := strings.Cut(formatted, " ")
	if !ok {
		return formatted
	}
	// A sign goes before the symbol: -$5.00, not $-5.00.
	sign := ""
	if strings.HasPrefix(number, "-") {
		sign, number = "-", number[1:]
	}
	// A symbol of letters alone (CHF) keeps its space; $ and € don't.
	if strings.IndexFunc(symbol, func(r rune) bool { return !unicode.IsLetter(r) }) < 0 {
		return sign + symbol + " " + number
	}
	return sign + symbol + number
}

func isDecimal(s string) bool {
	unsigned := strings.TrimPrefix(s, "-")
	whole, fraction, hasFraction := strings.Cut(unsigned, ".")
	return isDigits(whole) && (!hasFraction || isDigits(fraction))
}
