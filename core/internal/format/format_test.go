package format

import (
	"testing"
	"time"
)

func TestMoney(t *testing.T) {
	cases := []struct{ value, code, locale, want string }{
		{"1234.5", "USD", "en", "$1,234.50"},
		{"-5", "USD", "en", "-$5.00"},
		{"1234.5", "EUR", "de", "€1.234,50"},
		{"1234", "JPY", "ja", "￥1,234"},
		{"64.5", "CAD", "en", "CA$64.50"},
		{"64.5", "CAD", "en-CA", "$64.50"},
		{"1234.5", "CHF", "en", "CHF 1,234.50"},
		{"N/A", "USD", "en", "N/A"},
		{"12", "NOPE", "en", "12"},
		{"", "USD", "en", ""},
	}
	for _, c := range cases {
		if got := Money(c.value, c.code, c.locale); got != c.want {
			t.Errorf("Money(%q, %q, %q) = %q, want %q", c.value, c.code, c.locale, got, c.want)
		}
	}
}

func TestTime(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skip(err)
	}
	cases := []struct{ value, layout, want string }{
		// Form state's wall-clock time is already in the app's zone.
		{"2024-03-05T09:30:00.000", "2 Jan 2006 15:04", "5 Mar 2024 09:30"},
		// RFC 3339 is moved into it.
		{"2024-03-05T14:30:00Z", "2 Jan 2006 15:04", "5 Mar 2024 09:30"},
		{"2024-03-05", "2 Jan 2006", "5 Mar 2024"},
		{"0001-01-01T00:00:00.000", "2 Jan 2006", "0001-01-01T00:00:00.000"},
		{"soon", "2 Jan 2006", "soon"},
	}
	for _, c := range cases {
		if got := Time(c.value, c.layout, toronto); got != c.want {
			t.Errorf("Time(%q, %q) = %q, want %q", c.value, c.layout, got, c.want)
		}
	}
}

func TestLimit(t *testing.T) {
	if got, cut := Limit("Toronto", 10); got != "Toronto" || cut {
		t.Errorf("Limit under the length = %q, %t", got, cut)
	}
	if got, cut := Limit("Hello world again", 7); got != "Hello…" || !cut {
		t.Errorf("Limit = %q, %t, want Hello…", got, cut)
	}
	if got, _ := Limit("Ünïcödé", 4); got != "Ünï…" {
		t.Errorf("Limit counts characters, not bytes: %q", got)
	}
}

// A date is stored at midnight UTC; form state holds it as wall-clock time in
// the app's zone, the evening before in Toronto. Date shows the stored date.
func TestDateShowsAStoredDateOnItsDay(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skip(err)
	}
	if got := Date("1975-09-19T20:00:00.000", "2 Jan 2006", toronto); got != "20 Sep 1975" {
		t.Errorf("a date stored at midnight UTC shows as %q, want 20 Sep 1975", got)
	}
	// Any other time is on its date in the app's zone.
	if got := Date("1975-09-19T21:30:00.000", "2 Jan 2006", toronto); got != "19 Sep 1975" {
		t.Errorf("an evening time shows as %q, want 19 Sep 1975", got)
	}
}
