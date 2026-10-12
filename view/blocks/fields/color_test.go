package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
)

// The colour field put its value into an inline Alpine expression, so the
// value had to be written as plain JSON, without unicode escapes. Only a
// colour reaches the markup now (bfield.BrowserColour): a value that isn't
// one renders as black and never appears in the page.
func TestColorWritesOnlyAColourIntoItsMarkup(t *testing.T) {
	color := components.NewColorConcrete("Tint")
	color.SetValue([]string{"#a&b<c>"})
	var rendered bytes.Buffer

	if err := NewColor(color).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render colour: %v", err)
	}
	markup := rendered.String()
	if strings.Contains(markup, `\u00`) || strings.Contains(markup, "a&amp;b") {
		t.Fatalf("the value that isn't a colour reached the markup: %s", markup)
	}
	if !strings.Contains(markup, `value="#000000"`) {
		t.Fatalf("expected black for a value that isn't a colour, got %s", markup)
	}
}
