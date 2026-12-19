package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/field/fields"
)

func TestSingleLineSelectMarksItsTrigger(t *testing.T) {
	render := func(concrete *fields.SelectConcrete) string {
		t.Helper()
		var output bytes.Buffer
		if err := NewSelect(concrete).Component().Render(context.Background(), &output); err != nil {
			t.Fatalf("render select: %v", err)
		}
		return output.String()
	}

	if markup := render(fields.NewSelectConcrete("tags").Multiple().SingleLine()); !strings.Contains(markup, `<div class="ir-select-trigger multi" id="tags-trigger" data-select-single-line`) {
		t.Fatalf("expected the single-line trigger to be marked, got %s", markup)
	}
	if markup := render(fields.NewSelectConcrete("tags").Multiple()); strings.Contains(markup, `data-select-single-line`) {
		t.Fatalf("expected a wrapping select not to be marked, got %s", markup)
	}
}

// RemoteSearchDebounce was stored on the block but never reached the browser,
// which waited a fixed 300ms. The select's config carries it now.
func TestRemoteSelectSendsItsSearchDebounce(t *testing.T) {
	concrete := fields.NewSelectConcrete("person").RemoteSearchDebounce(750 * time.Millisecond)
	var output bytes.Buffer
	if err := NewSelect(concrete).Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render select: %v", err)
	}
	if markup := output.String(); !strings.Contains(markup, `&#34;remoteSearchDebounceMs&#34;:750`) {
		t.Fatalf("expected the select config to carry the 750ms debounce, got %s", markup)
	}
}

// A select without a label had no name: an aria-label in its Attributes went
// onto the hidden input, which names nothing, so a screen reader announced the
// combobox without saying what it chooses (the table's per-page select, a
// select in a table cell).
func TestSelectWithoutALabelIsNamedByItsAttributes(t *testing.T) {
	render := func(concrete *fields.SelectConcrete) string {
		t.Helper()
		var output bytes.Buffer
		if err := NewSelect(concrete).Component().Render(context.Background(), &output); err != nil {
			t.Fatalf("render select: %v", err)
		}
		return output.String()
	}
	// openTag is the opening tag of the element with the given id.
	openTag := func(markup, id string) string {
		t.Helper()
		at := strings.Index(markup, `id="`+id+`"`)
		if at < 0 {
			t.Fatalf("no element with id %q in %s", id, markup)
		}
		start := strings.LastIndex(markup[:at], "<")
		end := at + strings.Index(markup[at:], ">")
		return markup[start : end+1]
	}

	markup := render(fields.NewSelectConcrete("per").Attributes(map[string]any{"aria-label": "Rows per page"}))
	if trigger := openTag(markup, "per-trigger"); !strings.Contains(trigger, `aria-label="Rows per page"`) {
		t.Fatalf("expected the trigger to be named, got %s", trigger)
	}
	if hidden := openTag(markup, "per"); strings.Contains(hidden, "aria-label") {
		t.Fatalf("expected the hidden input to carry no name, got %s", hidden)
	}

	markup = render(fields.NewSelectConcrete("tags").Multiple().Attributes(map[string]any{"aria-labelledby": "tags-heading"}))
	if trigger := openTag(markup, "tags-trigger"); !strings.Contains(trigger, `aria-labelledby="tags-heading"`) {
		t.Fatalf("expected the multiple select's trigger to be named, got %s", trigger)
	}

	// A label of its own names it, as before.
	markup = render(fields.NewSelectConcrete("hue").Label("Colour").Attributes(map[string]any{"aria-label": "Shade"}))
	if trigger := openTag(markup, "hue-trigger"); !strings.Contains(trigger, `aria-labelledby="`+LabelID("hue")+`"`) || strings.Contains(trigger, "Shade") {
		t.Fatalf("expected the label to name the trigger, got %s", trigger)
	}
}
