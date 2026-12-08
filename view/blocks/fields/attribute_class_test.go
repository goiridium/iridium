package fields

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field/fields"
)

// openingTag returns the first opening tag in markup that matches pattern.
func openingTag(t *testing.T, markup, pattern string) string {
	t.Helper()
	tag := regexp.MustCompile(pattern).FindString(markup)
	if tag == "" {
		t.Fatalf("no tag matches %s in %s", pattern, markup)
	}
	return tag
}

func renderComponent(t *testing.T, component templ.Component) string {
	t.Helper()
	var output bytes.Buffer
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatal(err)
	}
	return output.String()
}

// A textarea spread Attributes after its own class, so a passed class became
// a second class attribute, which the browser ignores.
func TestTextAreaMergesAPassedClass(t *testing.T) {
	concrete := fields.NewTextAreaConcrete("Notes").Attributes(templ.Attributes{"class": "app-notes", "data-test": "notes"})
	tag := openingTag(t, renderComponent(t, NewTextArea(concrete).Component()), `<textarea[^>]*>`)
	if strings.Count(tag, "class=") != 1 || !strings.Contains(tag, `class="ir-textarea app-notes"`) {
		t.Fatalf("want one class attribute with both classes, got %s", tag)
	}
	if !strings.Contains(tag, `data-test="notes"`) {
		t.Fatalf("the other attributes were lost: %s", tag)
	}
}

// The range input has no class of its own, so a passed class lands once.
func TestRangeKeepsAPassedClass(t *testing.T) {
	concrete := fields.NewRangeConcrete("Volume").Attributes(templ.Attributes{"class": "app-volume"})
	tag := openingTag(t, renderComponent(t, NewRange(concrete).Component()), `<input type="range"[^>]*>`)
	if strings.Count(tag, "class=") != 1 || !strings.Contains(tag, `class="app-volume"`) {
		t.Fatalf("want the passed class once, got %s", tag)
	}
}

// The custom select put a passed class on its hidden input, where it styles
// nothing; it belongs on the control people see. The other attributes (live
// requests, a filter's @change) stay on the hidden input.
func TestCustomSelectPutsAPassedClassOnItsControl(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		concrete := fields.NewSelectConcrete("tags").Attributes(templ.Attributes{"class": "app-tags", "data-test": "tags"})
		if multiple {
			concrete.Multiple()
		}
		markup := renderComponent(t, NewSelect(concrete).Component())
		trigger := openingTag(t, markup, `<div class="[^"]*ir-select-trigger[^"]*"[^>]*>`)
		if !strings.Contains(trigger, ` app-tags"`) {
			t.Errorf("multiple %v: the trigger lacks the passed class: %s", multiple, trigger)
		}
		hidden := openingTag(t, markup, `<input hidden id="tags"[^>]*>`)
		if strings.Contains(hidden, "app-tags") || !strings.Contains(hidden, `data-test="tags"`) {
			t.Errorf("multiple %v: want the class off the hidden input and the rest on it, got %s", multiple, hidden)
		}
	}
}
