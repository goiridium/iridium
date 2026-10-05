package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/core/field/components"
)

func TestDisabledSwitchDoesNotSubmitItsHiddenFalseFallback(t *testing.T) {
	var output bytes.Buffer
	component := NewSwitch(components.NewSwitchConcrete("enabled").Disabled()).Component()
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("render switch: %v", err)
	}

	markup := output.String()
	if !strings.Contains(markup, `type="hidden"`) || !strings.Contains(markup, `value="false" disabled`) {
		t.Fatalf("disabled switch fallback remained successful: %s", markup)
	}
}

// submittedSwitch reads a rendered switch as a browser would: whether the
// user can toggle the checkbox, and the values the form submits for it.
func submittedSwitch(t *testing.T, markup, name string) (togglable bool, values []string) {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup))
	if err != nil {
		t.Fatalf("parse switch: %v", err)
	}
	doc.Find("input").Each(func(_ int, input *goquery.Selection) {
		if input.AttrOr("name", "") != name {
			return
		}
		_, disabled := input.Attr("disabled")
		if input.AttrOr("type", "") == "checkbox" {
			togglable = !disabled
			if _, checked := input.Attr("checked"); checked && !disabled {
				values = append(values, input.AttrOr("value", "on"))
			}
			return
		}
		if !disabled {
			values = append(values, input.AttrOr("value", ""))
		}
	})
	return togglable, values
}

func renderSwitch(t *testing.T, concrete *components.SwitchConcrete) string {
	t.Helper()
	// A form sets the data path when it resolves the field.
	concrete.DataPathStr = concrete.GetID()
	var output bytes.Buffer
	if err := NewSwitch(concrete).Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render switch: %v", err)
	}
	return output.String()
}

// Browsers ignore readonly on a checkbox, so a read-only switch has to be
// locked some other way and still submit the value it shows.
func TestReadOnlySwitchCannotBeToggled(t *testing.T) {
	for _, tc := range []struct {
		name     string
		value    string
		checkbox bool
		want     string
	}{
		{name: "on", value: "true", want: "true"},
		{name: "off", value: "false", want: "false"},
		{name: "checkbox on", value: "true", checkbox: true, want: "true"},
		{name: "checkbox without a value", value: "", checkbox: true, want: "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			concrete := components.NewSwitchConcrete("Active").ReadOnly()
			if tc.checkbox {
				concrete.Checkbox()
			}
			concrete.SetValue([]string{tc.value})
			markup := renderSwitch(t, concrete)
			togglable, values := submittedSwitch(t, markup, "Active")
			if togglable {
				t.Errorf("a read-only switch can be toggled: %s", markup)
			}
			if len(values) != 1 || values[0] != tc.want {
				t.Errorf("a read-only switch submits %q, want [%q]", values, tc.want)
			}
		})
	}

	t.Run("editable", func(t *testing.T) {
		concrete := components.NewSwitchConcrete("Active")
		concrete.SetValue([]string{"true"})
		togglable, values := submittedSwitch(t, renderSwitch(t, concrete), "Active")
		if !togglable || len(values) != 2 || values[0] != "true" || values[1] != "false" {
			t.Errorf("an editable switch: togglable %v, submits %q", togglable, values)
		}
	})
}
