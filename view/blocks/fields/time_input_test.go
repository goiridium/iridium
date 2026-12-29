package fields_test

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"maps"
	"strings"
	"testing"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fields/config"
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

// A date field whose value may be empty has a button that empties it, in the
// place a postfix icon leaves it.
func TestATimeInputThatMayBeEmptyHasAClearButton(t *testing.T) {
	for name, test := range map[string]struct {
		configure func(*fields.TimeConcrete)
		clears    bool
		// What the box keeps free at its end.
		space string
	}{
		"an optional field":   {func(*fields.TimeConcrete) {}, true, "data-icon-right"},
		"with a postfix icon": {func(f *fields.TimeConcrete) { f.PostfixIcon(icons.Clock) }, true, "data-icon-right-double"},
		"a required field":    {func(f *fields.TimeConcrete) { f.RequiredBool = true }, false, ""},
		"a disabled field":    {func(f *fields.TimeConcrete) { f.DisabledBool = true }, false, ""},
		"a read-only field":   {func(f *fields.TimeConcrete) { f.ReadOnlyBool = true }, false, ""},
	} {
		timeField := fields.NewTimeConcrete("Founded")
		test.configure(timeField)
		var html bytes.Buffer
		if err := blockfields.NewTime(timeField).Component().Render(context.Background(), &html); err != nil {
			t.Fatalf("%s: render: %v", name, err)
		}
		rendered := html.String()
		_, button, clears := strings.Cut(rendered, "data-input-clear")
		if clears != test.clears {
			t.Errorf("%s: has a clear button: %v, want %v", name, clears, test.clears)
		}
		if button, _, _ = strings.Cut(button, ">"); clears && !strings.Contains(button, `aria-label="Clear"`) {
			t.Errorf("%s: the clear button isn't named: %s", name, button)
		}
		_, box, _ := strings.Cut(rendered, `x-ref="input"`)
		if box, _, _ = strings.Cut(box, ">"); !strings.Contains(box, test.space) || test.space == "" && strings.Contains(box, "data-icon-right") {
			t.Errorf("%s: the box keeps %q free, got %s", name, test.space, box)
		}
	}
}

// The script says what is wrong with typed text, in the page's language and
// the field's own words: only it can write a date as the box shows it.
func TestATimeInputThatTakesTypingSaysWhatIsWrongWithText(t *testing.T) {
	messages := func(configure func(*fields.TimeConcrete)) map[string]string {
		t.Helper()
		timeField := fields.NewTimeConcrete("Founded")
		configure(timeField)
		var page bytes.Buffer
		if err := blockfields.NewTime(timeField).Component().Render(context.Background(), &page); err != nil {
			t.Fatal(err)
		}
		_, given, found := strings.Cut(page.String(), ` data-picker-messages="`)
		if !found {
			return nil
		}
		given, _, _ = strings.Cut(given, `"`)
		var texts map[string]string
		if err := json.Unmarshal([]byte(html.UnescapeString(given)), &texts); err != nil {
			t.Fatal(err)
		}
		return texts
	}

	if got := messages(func(*fields.TimeConcrete) {}); got != nil {
		t.Errorf("a box that takes no typing has %v", got)
	}
	want := map[string]string{
		"like":        "Type a date like %s",
		"min":         "Must be after or equal to %s",
		"max":         "Must be before or equal to %s",
		"unavailable": "This date isn't available. Choose another.",
	}
	if got := messages(func(f *fields.TimeConcrete) { f.AllowInputBool = true }); !maps.Equal(got, want) {
		t.Errorf("a date: %v, want %v", got, want)
	}
	for name, test := range map[string]struct {
		configure func(*fields.TimeConcrete)
		key, want string
	}{
		"a time":     {func(f *fields.TimeConcrete) { f.HideCalendarBool = true }, "like", "Type a time like %s"},
		"a range":    {func(f *fields.TimeConcrete) { f.ModeConst = config.ModeRange }, "like", "Type dates like %s"},
		"many dates": {func(f *fields.TimeConcrete) { f.ModeConst = config.ModeMultiple }, "like", "Type dates like %s"},
		"its own words": {func(f *fields.TimeConcrete) {
			f.ValidationMessagesMap = map[string]string{"validation.datetime": "Which day?"}
		}, "like", "Which day?"},
		"its own words for a limit": {func(f *fields.TimeConcrete) {
			f.ValidationMessagesMap = map[string]string{"validation.after_or_equal": "We open on {0}"}
		}, "min", "We open on %s"},
	} {
		got := messages(func(f *fields.TimeConcrete) {
			f.AllowInputBool = true
			test.configure(f)
		})
		if got[test.key] != test.want {
			t.Errorf("%s: %q, want %q", name, got[test.key], test.want)
		}
	}
}
