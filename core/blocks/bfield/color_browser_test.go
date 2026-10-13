package bfield

import "testing"

// The browser keeps a colour input's value only as #rrggbb in lower case and
// turns anything else into black, while the field rendered and compared the
// stored text: a default of #FF8800 showed "#FF8800" beside a swatch that
// submitted #ff8800, and a read-only colour holding it refused every request
// of its form as a changed value.
func TestBrowserColourIsTheValueTheBrowserKeeps(t *testing.T) {
	for _, tc := range []struct{ value, fallback, want string }{
		{"#FF8800", "", "#ff8800"},
		{"#ff8800", "", "#ff8800"},
		{"#F80", "", "#ff8800"},
		{"red", "#ABCDEF", "#abcdef"},
		{"", "#00FF00", "#00ff00"},
		{"#12345g", "", "#000000"},
		{"", "red", "#000000"},
		{"", "", "#000000"},
	} {
		if got := BrowserColour(tc.value, tc.fallback); got != tc.want {
			t.Errorf("BrowserColour(%q, %q) = %q, want %q", tc.value, tc.fallback, got, tc.want)
		}
	}
}
