package fields

import (
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field/components"
)

// A label's for must name a labelable control. The custom select's for named
// its hidden input, so clicking the label did nothing and the trigger was
// announced by its placeholder ("Make a selection"), never by the label.
func TestLabelsNameTheirControls(t *testing.T) {
	t.Run("text input", func(t *testing.T) {
		doc := renderDocument(t, NewInput(components.NewInputConcrete("Name").Label("Name")).Component())
		label := doc.Find("label.ir-field-label")
		if got, _ := label.Attr("for"); got != "Name" {
			t.Errorf("label for = %q, want the input's id", got)
		}
		if got, _ := label.Attr("id"); got != "Name-label" {
			t.Errorf("label id = %q", got)
		}
	})

	t.Run("custom select", func(t *testing.T) {
		sel := components.NewSelectConcrete("Region").Label("Region").
			Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{{Key: "a", Value: "A"}}))
		doc := renderDocument(t, NewSelect(sel).Component())
		label := doc.Find("label.ir-field-label")
		if _, ok := label.Attr("for"); ok {
			t.Error("the label names the hidden input with for")
		}
		trigger := doc.Find("#Region-trigger")
		if got, _ := trigger.Attr("role"); got != "combobox" {
			t.Errorf("trigger role = %q, want combobox", got)
		}
		labelledBy, _ := trigger.Attr("aria-labelledby")
		labelID, _ := label.Attr("id")
		if labelledBy == "" || labelledBy != labelID {
			t.Errorf("trigger aria-labelledby = %q, label id = %q", labelledBy, labelID)
		}
	})
}
