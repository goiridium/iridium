package tools

import "testing"

func TestContrastTextColor(t *testing.T) {
	cases := map[string]string{
		"#FFFFFF":   "#000000",
		"#000":      "#FFFFFF",
		"ffff00":    "#000000",
		"#0000FF":   "#FFFFFF",
		"#FF0000":   "#000000",
		"#808080":   "#000000",
		"#6B21A8":   "#FFFFFF",
		"#2563EBcc": "#FFFFFF",
		"#fa0f":     "#000000",
		"red":       "#000000",
		"":          "#000000",
	}
	for background, want := range cases {
		if got := ContrastTextColor(background); got != want {
			t.Errorf("ContrastTextColor(%q) = %s, want %s", background, got, want)
		}
	}
}

func TestOpaqueContrastTextColor(t *testing.T) {
	cases := map[string]string{
		"#FFFFFF":   "#000000",
		"#000":      "#FFFFFF",
		"1e3a8a":    "#FFFFFF",
		"#2563EBff": "#FFFFFF",
		"#fffF":     "#000000",
		// Translucent or non-hex backgrounds show what is beneath them.
		"#2563EBcc": "",
		"#fff8":     "",
		"color-mix(in oklab, #22c55e 10%, transparent)": "",
		"rgb(0 0 0 / 10%)":  "",
		"oklch(0.5 0.2 40)": "",
		"var(--primary)":    "",
		"red":               "",
		"":                  "",
	}
	for background, want := range cases {
		got, ok := OpaqueContrastTextColor(background)
		if ok != (want != "") || got != want {
			t.Errorf("OpaqueContrastTextColor(%q) = %q, %v; want %q", background, got, ok, want)
		}
	}
}
