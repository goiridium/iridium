package components

import "testing"

func TestBadgeCustomStyle(t *testing.T) {
	cases := map[string]string{
		"":                                     "",
		"#1e3a8a":                              "background-color: #1e3a8a; border-color: #1e3a8a; color: #FFFFFF;",
		"#fde047":                              "background-color: #fde047; border-color: #fde047; color: #000000;",
		"background:#1e3a8a":                   "background:#1e3a8a; color: #FFFFFF;",
		"background-color: #fde047;":           "background-color: #fde047; color: #000000;",
		"background: #1e3a8a; color: hotpink;": "background: #1e3a8a; color: hotpink;",
		"background: var(--primary)":           "background: var(--primary)",
		"#1e3a8a80":                            "background-color: #1e3a8a80; border-color: #1e3a8a80;",
		"oklch(0.6 0.2 40)":                    "background-color: oklch(0.6 0.2 40); border-color: oklch(0.6 0.2 40);",
		"background: #1e3a8a80":                "background: #1e3a8a80",
	}
	for input, want := range cases {
		if got := badgeCustomStyle(input); got != want {
			t.Errorf("badgeCustomStyle(%q) = %q, want %q", input, got, want)
		}
	}
}
