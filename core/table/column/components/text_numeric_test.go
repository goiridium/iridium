package components

import "testing"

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
