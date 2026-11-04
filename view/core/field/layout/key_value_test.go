package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
)

func renderKeyValue(t *testing.T, disabled bool) *goquery.Document {
	t.Helper()
	kv := repeater.NewKeyValueConcrete("Attributes")
	kv.KeyLabelStr = "Attribute"
	kv.ValueLabelStr = "Setting"
	kv.AddLabelStr = "Add attribute"
	kv.ReorderableBool = true
	kv.DeletableBool = true
	kv.DisabledBool = disabled
	kv.MaxCount = 100
	rows := make([]field.IField, 0, 2)
	for _, id := range []string{"attr-a", "attr-b"} {
		row := repeater.NewRepeaterCardConcrete("Attributes")
		row.ReorderableBool = true
		row.DeletableBool = true
		row.DisabledBool = disabled
		row.SetRepeaterItemID(id)
		rows = append(rows, row)
	}
	kv.SetFields(rows)

	var rendered bytes.Buffer
	if err := NewKeyValue(kv).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render key-value field: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(rendered.String()))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// The rows sit under the column headings, and each row's icon-only drag
// handle and remove button have accessible names.
func TestKeyValueRowsHaveHeadingsAndNamedControls(t *testing.T) {
	doc := renderKeyValue(t, false)
	var headings []string
	doc.Find(".ir-key-value-heading").Each(func(_ int, s *goquery.Selection) { headings = append(headings, s.Text()) })
	if strings.Join(headings, ",") != "Attribute,Setting" {
		t.Fatalf("headings = %q, want the key and value labels", headings)
	}
	rows := doc.Find("[data-repeater-card]")
	if rows.Length() != 2 {
		t.Fatalf("rendered %d rows, want 2", rows.Length())
	}
	rows.Each(func(i int, row *goquery.Selection) {
		for _, control := range []string{"[data-repeater-handle]", "[data-repeater-remove]"} {
			if name, _ := row.Find(control).Attr("aria-label"); name == "" {
				t.Errorf("row %d: %s has no accessible name", i, control)
			}
		}
	})
	if got := strings.TrimSpace(doc.Find("[data-key-value-add]").Text()); got != "Add attribute" {
		t.Fatalf("add button = %q, want the add label", got)
	}
}

// A disabled key-value field offers no way to add, remove or reorder rows.
func TestDisabledKeyValueHasNoRowControls(t *testing.T) {
	doc := renderKeyValue(t, true)
	for _, control := range []string{"[data-repeater-handle]", "[data-repeater-remove]", "[data-key-value-add]", "[x-sort]"} {
		if n := doc.Find(control).Length(); n != 0 {
			t.Errorf("a disabled key-value field renders %d %s", n, control)
		}
	}
}
