package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
)

// The Alpine CSP build's parser doesn't decode \u escapes, so the colour
// value in x-data must not use them: "a&b" arrived as "au0026b".
func TestColorWritesItsValueWithoutUnicodeEscapes(t *testing.T) {
	color := components.NewColorConcrete("Tint")
	color.SetValue([]string{"#a&b<c>"})
	var rendered bytes.Buffer

	if err := NewColor(color).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render colour: %v", err)
	}
	markup := rendered.String()
	if strings.Contains(markup, `\u00`) {
		t.Fatalf("expected no unicode escapes in the Alpine expression, got %s", markup)
	}
	if !strings.Contains(markup, `x-data="{ val: &#34;#a&amp;b&lt;c&gt;&#34; }"`) {
		t.Fatalf("expected the value as a plain JSON string, got %s", markup)
	}
}
