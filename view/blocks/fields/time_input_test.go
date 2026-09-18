package fields_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
	fields "github.com/iridiumgo/iridium/view/blocks/fields"
)

func TestTimeInputRendersItsFormName(t *testing.T) {
	timeField := components.NewTimeConcrete("StartTime")
	timeField.DataPathStr = "StartTime"

	var html bytes.Buffer
	if err := fields.NewTime(timeField).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render time input: %v", err)
	}

	rendered := html.String()

	// The visible input is display-only. It carries the field identity via
	// data-name, while the picker's hidden ISO inputs (created client-side)
	// carry the same name as the submission value. Giving the visible input
	// a name attribute would submit the display string alongside the hidden
	// ISO value and be rejected as a duplicate control.
	if !strings.Contains(rendered, `data-name="StartTime"`) {
		t.Fatalf("expected the time input to render its data-name, got %s", rendered)
	}
	if strings.Contains(rendered, ` name="StartTime"`) {
		t.Fatalf("expected the display input to have no form name, got %s", rendered)
	}
}
