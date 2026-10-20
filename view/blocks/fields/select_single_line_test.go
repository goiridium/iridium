package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
)

func TestSingleLineSelectMarksItsTrigger(t *testing.T) {
	render := func(concrete *components.SelectConcrete) string {
		t.Helper()
		var output bytes.Buffer
		if err := NewSelect(concrete).Component().Render(context.Background(), &output); err != nil {
			t.Fatalf("render select: %v", err)
		}
		return output.String()
	}

	if markup := render(components.NewSelectConcrete("tags").Multiple().SingleLine()); !strings.Contains(markup, `<div class="ir-select-trigger multi" id="tags-trigger" data-select-single-line`) {
		t.Fatalf("expected the single-line trigger to be marked, got %s", markup)
	}
	if markup := render(components.NewSelectConcrete("tags").Multiple()); strings.Contains(markup, `data-select-single-line`) {
		t.Fatalf("expected a wrapping select not to be marked, got %s", markup)
	}
}
