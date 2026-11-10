package config

import (
	"context"
	"strings"
	"testing"
)

// The default app icon is the Iridium mark, drawn with the classes the
// stylesheet shades by theme, and resizing it keeps them.
func TestDefaultAppIconIsTheIridiumMark(t *testing.T) {
	var out strings.Builder
	if err := NewIridiumConfig().AppIcon.Size("xl").Component().Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{`class="ir-mark"`, `width="48"`, `class="ir-mark-s1"`, `class="ir-mark-ink"`, `>Ir</text>`} {
		if !strings.Contains(html, want) {
			t.Errorf("default app icon is missing %s in %s", want, html)
		}
	}
}
