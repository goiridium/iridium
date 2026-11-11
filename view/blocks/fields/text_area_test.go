package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/core/field/components"
)

// The HTML parser drops one newline right after <textarea>, so a value that
// starts with a newline lost it in the browser and was saved without it (a
// read-only textarea failed every save instead).
func TestTextAreaShowsItsValueExactly(t *testing.T) {
	for _, value := range []string{"\nnotes", "\n\ntwo blank lines", "notes", "line one\nline two", "", " spaced", "<b>&amp;</b>"} {
		for _, readOnly := range []bool{false, true} {
			concrete := components.NewTextAreaConcrete("Notes")
			if readOnly {
				concrete.ReadOnly()
			}
			concrete.SetValue([]string{value})
			var output bytes.Buffer
			if err := NewTextArea(concrete).Component().Render(context.Background(), &output); err != nil {
				t.Fatalf("render textarea: %v", err)
			}
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(output.String()))
			if err != nil {
				t.Fatalf("parse textarea: %v", err)
			}
			if got := doc.Find("textarea").Text(); got != value {
				t.Errorf("read-only %v: the browser shows %q for %q (%s)", readOnly, got, value, output.String())
			}
		}
	}
}

// A textarea set not to check spelling rendered no spellcheck attribute, and
// browsers check a textarea's spelling by default. A set value renders as
// spellcheck="true" or "false"; unset, the attribute is left out.
func TestTextAreaSaysWhetherToCheckSpelling(t *testing.T) {
	for name, tc := range map[string]struct {
		set, on bool
		want    string
		present bool
	}{
		"unset": {present: false},
		"on":    {set: true, on: true, want: "true", present: true},
		"off":   {set: true, on: false, want: "false", present: true},
	} {
		concrete := components.NewTextAreaConcrete("Notes")
		concrete.SpellCheckSetBool, concrete.SpellCheckBool = tc.set, tc.on
		var output bytes.Buffer
		if err := NewTextArea(concrete).Component().Render(context.Background(), &output); err != nil {
			t.Fatalf("render textarea: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(output.String()))
		if err != nil {
			t.Fatalf("parse textarea: %v", err)
		}
		got, present := doc.Find("textarea").Attr("spellcheck")
		if present != tc.present || got != tc.want {
			t.Errorf("%s: spellcheck=%q (present %t), want %q (present %t)", name, got, present, tc.want, tc.present)
		}
	}
}
