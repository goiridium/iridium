package table

import "testing"

// A row tint that isn't an opaque hex colour shows the page beneath it, so the
// row keeps the theme's text colour instead of a forced black that can't be
// read in dark mode.
func TestRowBackgroundColourSetsTextColourOnlyForOpaqueHex(t *testing.T) {
	cases := map[string]string{
		"#1e3a8a": "background-color: #1e3a8a; color: #FFFFFF; --ir-row-foreground: #FFFFFF;",
		"#fde047": "background-color: #fde047; color: #000000; --ir-row-foreground: #000000;",
		"color-mix(in oklab, #22c55e 10%, transparent)": "background-color: color-mix(in oklab, #22c55e 10%, transparent);",
		"#22c55e1a":       "background-color: #22c55e1a;",
		"rgb(0 0 0 / 5%)": "background-color: rgb(0 0 0 / 5%);",
		"var(--row-tint)": "background-color: var(--row-tint);",
	}
	for colour, want := range cases {
		row := &TableRowInstance{RowBackgroundColor: colour}
		attrs := row.RowAttributesMerged()
		if got := attrs["style"]; got != want {
			t.Errorf("RowBackgroundColor %q: style = %q, want %q", colour, got, want)
		}
		if attrs["data-row-colored"] != true {
			t.Errorf("RowBackgroundColor %q: missing data-row-colored", colour)
		}
	}
}
