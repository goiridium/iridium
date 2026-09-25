package components

import (
	"strings"
	"testing"
)

func TestFormatNumber(t *testing.T) {
	cases := []struct{ value, locale, want string }{
		{"1700000", "en", "1,700,000"},
		{"-1234", "en", "-1,234"},
		{"1234.50", "en", "1,234.50"},
		{"1234567", "de", "1.234.567"},
		{"42", "en", "42"},
		{"N/A", "en", "N/A"},
		{"", "en", ""},
		{"1e6", "en", "1e6"},
		{"-0.5", "en", "-0.5"},
		{"1234.5", "de", "1.234,5"},
		{"12345678901234567.25", "en", "12,345,678,901,234,567.25"},
		{"1.", "en", "1."},
		{"+5", "en", "+5"},
	}
	for _, c := range cases {
		if got := formatNumber(c.value, c.locale); got != c.want {
			t.Errorf("formatNumber(%q, %q) = %q, want %q", c.value, c.locale, got, c.want)
		}
	}
}

// Numeric cells are localised for display only, so the number a user reads
// must be the number stored. Arabic prints its own digits, and the decimal
// separator lookup assumed Latin ones: "1234567.50" rendered as
// "١٬٢٣٤٬٥٦٧١٫٥50" (the localised "1.5" spliced in), which reads as a
// different number.
func TestFormatNumberKeepsTheValueInEveryShippedLocale(t *testing.T) {
	if got, want := formatNumber("1234567.50", "ar"), "١٬٢٣٤٬٥٦٧٫٥٠"; got != want {
		t.Errorf(`formatNumber("1234567.50", "ar") = %q, want %q`, got, want)
	}

	// The locales i18n ships catalogs for.
	locales := []string{"en", "fr", "es", "de", "pt", "pt-br", "ja", "ko", "zh", "zh-tw", "ar"}
	for _, locale := range locales {
		for _, value := range []string{"1234567.50", "-1234.5", "0.25", "42", "1000"} {
			got := formatNumber(value, locale)
			unsigned := strings.TrimPrefix(value, "-")
			_, fraction, _ := strings.Cut(unsigned, ".")

			var digits strings.Builder
			runes := []rune(got)
			for _, r := range runes {
				if d := digitValue(r); d >= 0 {
					digits.WriteByte(byte('0' + d))
				}
			}
			if want := strings.Replace(unsigned, ".", "", 1); digits.String() != want {
				t.Errorf("%s: formatNumber(%q) = %q, reads as digits %q, want %q", locale, value, got, digits.String(), want)
				continue
			}
			if fraction != "" {
				tail := runes[len(runes)-len(fraction):]
				separator := runes[len(runes)-len(fraction)-1]
				for _, r := range tail {
					if digitValue(r) < 0 {
						t.Errorf("%s: formatNumber(%q) = %q, fraction is not all digits", locale, value, got)
					}
				}
				if digitValue(separator) >= 0 {
					t.Errorf("%s: formatNumber(%q) = %q, no decimal separator before the fraction", locale, value, got)
				}
			}
			if strings.HasPrefix(value, "-") != strings.HasPrefix(got, "-") {
				t.Errorf("%s: formatNumber(%q) = %q, sign changed", locale, value, got)
			}
		}
	}
}

func digitValue(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= '٠' && r <= '٩': // Arabic-Indic
		return int(r - '٠')
	case r >= '۰' && r <= '۹': // Extended Arabic-Indic
		return int(r - '۰')
	}
	return -1
}
