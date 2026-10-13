package bfield

import "testing"

// The browser keeps a colour input's value only as #rrggbb in lower case,
// while the field rendered and compared the stored text: a default of #FF8800
// showed "#FF8800" beside a swatch that submitted #ff8800, and a read-only
// colour holding it refused every request of its form as a changed value. An
// empty or unreadable value is no colour, not black.
func TestBrowserColourIsTheValueTheBrowserKeeps(t *testing.T) {
	for _, tc := range []struct{ value, want string }{
		{"#FF8800", "#ff8800"},
		{"#ff8800", "#ff8800"},
		{"#F80", "#ff8800"},
		{"red", ""},
		{"#12345g", ""},
		{"", ""},
	} {
		if got := BrowserColour(tc.value); got != tc.want {
			t.Errorf("BrowserColour(%q) = %q, want %q", tc.value, got, tc.want)
		}
	}
}
