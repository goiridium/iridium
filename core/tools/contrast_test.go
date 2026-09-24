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
