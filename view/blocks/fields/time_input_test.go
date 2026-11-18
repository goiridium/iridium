package fields_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/field/fields"
	blockfields "github.com/goiridium/iridium/view/blocks/fields"
)

func TestTimeInputRendersItsFormName(t *testing.T) {
	timeField := fields.NewTimeConcrete("StartTime")
	timeField.DataPathStr = "StartTime"
	timeField.ValueArr = []string{"0000-01-01T09:00:00.000"}

	var html bytes.Buffer
	if err := blockfields.NewTime(timeField).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render time input: %v", err)
	}

	rendered := html.String()

	// The visible input is display-only. Its server-rendered hidden fallback
	// keeps a complete submission valid before the picker script hydrates.
	if !strings.Contains(rendered, `data-name="StartTime"`) {
		t.Fatalf("expected the time input to render its data-name, got %s", rendered)
	}
	if !strings.Contains(rendered, `type="hidden" name="StartTime" value="0000-01-01T09:00:00.000"`) {
		t.Fatalf("expected the time input to render its hidden fallback value, got %s", rendered)
	}

	visibleStart := strings.Index(rendered, `x-ref="input"`)
	visibleEnd := strings.Index(rendered[visibleStart:], `>`)
	if visibleStart < 0 || visibleEnd < 0 {
		t.Fatalf("expected to find the display input, got %s", rendered)
	}
	if strings.Contains(rendered[visibleStart:visibleStart+visibleEnd], ` name=`) {
		t.Fatalf("expected the display input to have no form name, got %s", rendered)
	}
}

func TestTimeInputMarksAReadOnlyPickerOnItsRoot(t *testing.T) {
	pickerRoot := func(readOnly bool) string {
		timeField := fields.NewTimeConcrete("Occurrences")
		timeField.DataPathStr = "Occurrences"
		timeField.ReadOnlyBool = readOnly

		var html bytes.Buffer
		if err := blockfields.NewTime(timeField).Component().Render(context.Background(), &html); err != nil {
			t.Fatalf("render time input: %v", err)
		}
		rendered := html.String()
		rootStart := strings.Index(rendered, `x-data="global_date_picker"`)
		if rootStart < 0 {
			t.Fatalf("expected to find the picker root, got %s", rendered)
		}
		return rendered[rootStart : rootStart+strings.Index(rendered[rootStart:], `>`)]
	}

	// Flatpickr sets readonly on every input it manages, so the picker reads
	// Iridium's read-only state from its root.
	if root := pickerRoot(true); !strings.Contains(root, ` data-picker-readonly`) {
		t.Fatalf("expected a read-only picker to mark its root, got %s", root)
	}
	if root := pickerRoot(false); strings.Contains(root, ` data-picker-readonly`) {
		t.Fatalf("expected an editable picker to leave its root unmarked, got %s", root)
	}
}
