package fields

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/field/fields"
)

func renderColour(t *testing.T, color *fields.ColorConcrete) string {
	t.Helper()
	var rendered bytes.Buffer
	if err := NewColor(color).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render colour: %v", err)
	}
	return rendered.String()
}

// The colour field put its value into an inline Alpine expression, so the
// value had to be written as plain JSON, without unicode escapes. Only a
// colour reaches the markup now (bfield.BrowserColour): a value that isn't
// one renders as no colour and never appears in the page.
func TestColorWritesOnlyAColourIntoItsMarkup(t *testing.T) {
	color := fields.NewColorConcrete("Tint")
	color.SetValue([]string{"#a&b<c>"})
	markup := renderColour(t, color)
	if strings.Contains(markup, `\u00`) || strings.Contains(markup, "a&amp;b") {
		t.Fatalf("the value that isn't a colour reached the markup: %s", markup)
	}
	if !strings.Contains(markup, "data-empty") {
		t.Fatalf("expected no colour for a value that isn't one, got %s", markup)
	}
}

// A colour input always holds a colour, so an empty field showed and saved
// black. An empty field's input has no name, so it posts nothing, and a clear
// button empties a field that holds one unless it must keep it.
func TestAnEmptyColourPostsNothing(t *testing.T) {
	input := regexp.MustCompile(`<input[^>]*type="color"[^>]*>`)
	named := regexp.MustCompile(`\sname="Tint"`)
	empty := fields.NewColorConcrete("Tint")
	empty.SetValue([]string{""})
	markup := renderColour(t, empty)
	if tag := input.FindString(markup); named.MatchString(tag) || !strings.Contains(tag, `data-name="Tint"`) {
		t.Errorf("an empty colour's input should have no name, only data-name: %s", tag)
	}
	// Browsers log a warning about a value that isn't a colour.
	if tag := input.FindString(markup); strings.Contains(tag, " value=") {
		t.Errorf("an empty colour's input should have no value: %s", tag)
	}
	if !strings.Contains(markup, "data-empty") || strings.Contains(markup, "#000000") {
		t.Errorf("an empty colour should show no colour, not black: %s", markup)
	}

	held := fields.NewColorConcrete("Tint")
	held.SetValue([]string{"#FF8800"})
	markup = renderColour(t, held)
	if tag := input.FindString(markup); !named.MatchString(tag) || !strings.Contains(tag, `value="#ff8800"`) {
		t.Errorf("a colour should post as the browser keeps it: %s", tag)
	}
	if !strings.Contains(markup, "ir-color-clear") {
		t.Errorf("a colour that may be empty should have a clear button: %s", markup)
	}

	held.Required()
	if markup := renderColour(t, held); strings.Contains(markup, "ir-color-clear") {
		t.Errorf("a required colour has a clear button: %s", markup)
	}
}
