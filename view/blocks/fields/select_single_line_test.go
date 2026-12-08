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
