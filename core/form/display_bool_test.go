package form_test

import (
	"bytes"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/form"
)

type displayBoolItem struct{ Done bool }

type displayBoolModel struct {
	ID        uint
	Text      bool
	Badge     bool
	Icon      bool
	OwnIcon   bool
	Unset     *bool
	Formatted bool
	State     bool
	Note      string
	Items     []displayBoolItem
}

// A bool read "true" or "false" in a display field, whatever the reader's
// language. It is the word in that language now: in a text, a badge, a row of
// a repeater and an icon's name. Callbacks still get the stored value, and a
// field whose FormatFn or StateFn maps the value shows what they return.
func TestABoolReadsAsAWordInADisplayField(t *testing.T) {
	record := displayBoolModel{
		ID: 1, Text: true, OwnIcon: true, Formatted: true, Note: "true", Items: []displayBoolItem{{Done: true}, {}},
	}
	schema := []field.IFormFieldResolvable[displayBoolModel]{
		display.NewText[displayBoolModel]("Text").Copyable(),
		display.NewBadge[displayBoolModel]("Badge").
			VariantFn(func(value string, _ *ctxform.Field[displayBoolModel]) (display.BadgeVariant, error) {
				if value == "false" {
					return display.BadgeWarning, nil
				}
				return display.BadgeSuccess, nil
			}),
		display.NewIcon[displayBoolModel]("Icon"),
		display.NewIcon[displayBoolModel]("OwnIcon").
			IconFn(func(string, *ctxform.Field[displayBoolModel]) (*icon.Icon, error) { return icons.Truck, nil }),
		display.NewText[displayBoolModel]("Unset").Placeholder("not set"),
		display.NewText[displayBoolModel]("Formatted").
			FormatFn(func(value string, _ *ctxform.Field[displayBoolModel]) (string, error) { return "format " + value, nil }),
		display.NewText[displayBoolModel]("State").
			StateFn(func(ctx *ctxform.Field[displayBoolModel]) (string, error) { return "true", nil }),
		display.NewText[displayBoolModel]("Note"),
		display.NewRepeater[displayBoolModel]("Items").Schema(display.NewText[displayBoolModel]("Done")),
	}

	for locale, want := range map[string]map[string]string{
		"fr": {
			"Text": "vrai", "Badge": "faux", "Icon": "faux", "Own icon": "vrai", "Unset": "not set",
			"Formatted": "format true", "State": "true", "Note": "true", "Done": "vrai",
		},
		"en": {"Text": "true", "Badge": "false", "Icon": "false", "Done": "true"},
	} {
		doc := displayedRecord(t, locale, record, schema...)
		for label, text := range want {
			if got := squash(displayValue(t, doc, label).Text()); got != text {
				t.Errorf("%s: %s shows %q, want %q", locale, label, got, text)
			}
		}
		if locale != "fr" {
			continue
		}
		if copied := displayValue(t, doc, "Text").Find("[data-copy-value]").AttrOr("data-copy-value", ""); copied != "vrai" {
			t.Errorf("a click copies %q, want the text as shown", copied)
		}
		if displayValue(t, doc, "Badge").Find(".ir-badge-warning").Length() != 1 {
			t.Error("the badge's VariantFn didn't get the stored false")
		}
	}
}

// displayedRecord renders schema for record in locale.
func displayedRecord[T core.Model](t *testing.T, locale string, record T, schema ...field.IFormFieldResolvable[T]) *goquery.Document {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[T]()
	viewdefaults.RegisterDefaultViews()
	rows := []T{record}
	resolvable := form.NewFormResolvable("records/{id}", form.New[T](slicedriver.New(&rows, nil)).ID("record").Operation("edit").Schema(schema...))
	request := httptest.NewRequest(http.MethodGet, "/records/1/form", nil)
	request.SetPathValue("id", "1")
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.Locale, locale))
	checkpoint, _ := renderStatefulFormRequest(t, resolvable, request)
	var markup bytes.Buffer
	for _, f := range checkpoint.FieldsArr {
		if err := f.Component().Render(request.Context(), &markup); err != nil {
			t.Fatal(err)
		}
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup.String()))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}
