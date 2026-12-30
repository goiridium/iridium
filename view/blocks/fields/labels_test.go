package fields

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field/fields"
)

// A label's for must name a labelable control. The custom select's for named
// its hidden input, so clicking the label did nothing and the trigger was
// announced by its placeholder ("Make a selection"), never by the label.
func TestLabelsNameTheirControls(t *testing.T) {
	t.Run("text input", func(t *testing.T) {
		doc := renderDocument(t, NewInput(fields.NewInputConcrete("Name").Label("Name")).Component())
		label := doc.Find("label.ir-field-label")
		if got, _ := label.Attr("for"); got != "Name" {
			t.Errorf("label for = %q, want the input's id", got)
		}
		if got, _ := label.Attr("id"); got != "Name-label" {
			t.Errorf("label id = %q", got)
		}
	})

	t.Run("custom select", func(t *testing.T) {
		sel := fields.NewSelectConcrete("Region").Label("Region").
			Options([]collections.Pair[string, string]{{Key: "a", Value: "A"}})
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

// Label("") on a required field left an asterisk on its own above the control,
// which had no name for a screen reader: "edit text, required". Its name is
// the field's in words, as its label is unless one is given.
func TestAControlWithoutALabelIsNamedAfterItsField(t *testing.T) {
	options := []collections.Pair[string, string]{{Key: "a", Value: "A"}}
	const name = "Rooms[2].FloorPlan"
	attributes := func(own bool) templ.Attributes {
		if own {
			return templ.Attributes{"aria-label": "Which floor"}
		}
		return nil
	}
	for control, render := range map[string]func(own bool) templ.Component{
		"input": func(own bool) templ.Component {
			return NewInput(fields.NewInputConcrete(name).Label("").Required().Attributes(attributes(own))).Component()
		},
		"textarea": func(own bool) templ.Component {
			return NewTextArea(fields.NewTextAreaConcrete(name).Label("").Required().Attributes(attributes(own))).Component()
		},
		"input[type=checkbox]": func(own bool) templ.Component {
			return NewSwitch(fields.NewSwitchConcrete(name).Label("").Required().Attributes(attributes(own))).Component()
		},
		"input[type=color]": func(own bool) templ.Component {
			return NewColor(fields.NewColorConcrete(name).Label("").Required().Attributes(attributes(own))).Component()
		},
		"input[type=range]": func(own bool) templ.Component {
			return NewRange(fields.NewRangeConcrete(name).Label("").Required().Attributes(attributes(own))).Component()
		},
		"input[type=text]": func(own bool) templ.Component {
			return NewTime(fields.NewTimeConcrete(name).Label("").Required().Attributes(attributes(own))).Component()
		},
		"fieldset": func(own bool) templ.Component {
			return NewRadio(fields.NewRadioConcrete(name).Label("").Required().Options(options).Attributes(attributes(own))).Component()
		},
		"[role=combobox]": func(own bool) templ.Component {
			return NewSelect(fields.NewSelectConcrete(name).Label("").Required().Options(options).Attributes(attributes(own))).Component()
		},
		"select": func(own bool) templ.Component {
			return NewSelectNative(fields.NewSelectNativeConcrete(name).Label("").Required().Options(options).Attributes(attributes(own))).Component()
		},
	} {
		t.Run(control, func(t *testing.T) {
			for own, want := range map[bool]string{false: "Floor plan", true: "Which floor"} {
				doc := renderDocument(t, render(own))
				if mark := doc.Find(".ir-field-label, .ir-required-icon"); mark.Length() > 0 {
					t.Errorf("a field without a label shows %q", mark.Text())
				}
				element := doc.Find(control)
				if got, _ := element.Attr("aria-label"); got != want || doc.Find("[aria-label='"+want+"']").Length() != 1 {
					t.Errorf("the control is named %q, want %q, on it alone", got, want)
				}
				if by, named := element.Attr("aria-labelledby"); named {
					t.Errorf("the control names %q as its label, which isn't there", by)
				}
			}
		})
	}
}
