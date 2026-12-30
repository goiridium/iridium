// Package format formats values for reading: the shared text of table cells
// and display fields. Nothing here depends on a model type.
package format

import (
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Number groups a plain decimal value with locale's separators and
// digits. Anything that isn't a plain decimal (blank, "N/A", 1e6) is
// returned as it is.
func Number(value, locale string) string {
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

// Digits writes the digits of text the way locale's numbers do.
func Digits(text, locale string) string {
	tag, err := language.Parse(locale)
	if err != nil {
		return text
	}
	return localDigits(message.NewPrinter(tag), text)
}

// localDigits replaces the digits 0 to 9 in text with those of printer's
// locale. Unicode has the ten digits of a script in a row.
func localDigits(printer *message.Printer, text string) string {
	zero := []rune(printer.Sprintf("%d", 0))[0]
	return strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return r
		}
		return zero + r - '0'
	}, text)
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
