package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field/fields"
)

func renderDocument(t *testing.T, component templ.Component) *goquery.Document {
	t.Helper()
	var output bytes.Buffer
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(output.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return doc
}

// describedText follows the control's aria-describedby to the text assistive
// technology reads with it.
func describedText(t *testing.T, doc *goquery.Document, control *goquery.Selection) string {
	t.Helper()
	if got, _ := control.Attr("aria-invalid"); got != "true" {
		t.Fatalf("expected aria-invalid=\"true\" on the control, got %q", got)
	}
	ids, _ := control.Attr("aria-describedby")
	var texts []string
	for _, id := range strings.Fields(ids) {
		target := doc.Find("#" + id)
		if target.Length() != 1 {
			t.Fatalf("aria-describedby names %q, which %d elements have", id, target.Length())
		}
		// A list's items are read as separate blocks.
		if items := target.Find("li"); items.Length() > 0 {
			target = items
		}
		target.Each(func(_ int, part *goquery.Selection) {
			texts = append(texts, strings.Join(strings.Fields(part.Text()), " "))
		})
	}
	return strings.Join(texts, " | ")
}

// A validation message is announced with its control: the control is marked
// invalid and names the message in aria-describedby.
func TestValidationMessagesDescribeTheirControl(t *testing.T) {
	const message = "Length must be between 2 and 100 characters (inclusive)"

	t.Run("text input", func(t *testing.T) {
		input := fields.NewInputConcrete("Name")
		input.ValidationMessageArr = []string{message}
		doc := renderDocument(t, NewInput(input).Component())
		if got := describedText(t, doc, doc.Find(`input#Name`)); got != message {
			t.Fatalf("described by %q, want %q", got, message)
		}
	})

	t.Run("several messages", func(t *testing.T) {
		input := fields.NewInputConcrete("Name")
		input.ValidationMessageArr = []string{message, "Must be unique"}
		doc := renderDocument(t, NewInput(input).Component())
		if got := describedText(t, doc, doc.Find(`input#Name`)); got != message+" | Must be unique" {
			t.Fatalf("described by %q, want both messages", got)
		}
	})

	t.Run("custom select trigger", func(t *testing.T) {
		sel := fields.NewSelectConcrete("Region").
			Options([]collections.Pair[string, string]{{Key: "a", Value: "A"}})
		sel.ValidationMessageArr = []string{"Pick a region"}
		doc := renderDocument(t, NewSelect(sel).Component())
		if got := describedText(t, doc, doc.Find(`#Region-trigger`)); got != "Pick a region" {
			t.Fatalf("described by %q", got)
		}
	})

	t.Run("radio group", func(t *testing.T) {
		radio := fields.NewRadioConcrete("Status").
			Options([]collections.Pair[string, string]{{Key: "a", Value: "A"}})
		radio.ValidationMessageArr = []string{"Pick a status"}
		doc := renderDocument(t, NewRadio(radio).Component())
		if got := describedText(t, doc, doc.Find(`fieldset#Status`)); got != "Pick a status" {
			t.Fatalf("described by %q", got)
		}
	})

	t.Run("an app's own description is kept", func(t *testing.T) {
		input := fields.NewInputConcrete("Name").Attributes(map[string]any{"aria-describedby": "name-hint"})
		input.ValidationMessageArr = []string{message}
		doc := renderDocument(t, NewInput(input).Component())
		if got, _ := doc.Find(`input#Name`).Attr("aria-describedby"); got != "name-hint Name-error" {
			t.Fatalf("aria-describedby = %q, want the app's id then the message's", got)
		}
		if input.GetAttributes()["aria-invalid"] != nil {
			t.Fatal("expected the field's own attribute map to stay unchanged")
		}
	})

	// The list of several messages opened only on mouse hover.
	t.Run("the list of several messages opens from the keyboard", func(t *testing.T) {
		input := fields.NewInputConcrete("Name")
		input.ValidationMessageArr = []string{message, "Must be unique"}
		doc := renderDocument(t, NewInput(input).Component())
		badge := doc.Find(`.ir-validation-badge`)
		for attribute, want := range map[string]string{
			"@focus":         "show",
			"@click":         "show",
			"@blur":          "hide",
			":aria-expanded": "open",
			"aria-label":     "All errors (2)",
		} {
			if got, _ := badge.Attr(attribute); got != want {
				t.Errorf("badge %s = %q, want %q", attribute, got, want)
			}
		}
		// Escape reaches it as every popup, before a modal it is in.
		list := badge.Closest(`[x-data="global_validation_popover"]`)
		if got, _ := list.Attr("@iridium:popover-close-all.window"); got != "closeForEscape($event)" {
			t.Errorf("Escape runs %q in the list, want closeForEscape($event)", got)
		}
	})

	t.Run("a valid field has neither", func(t *testing.T) {
		doc := renderDocument(t, NewInput(fields.NewInputConcrete("Name")).Component())
		control := doc.Find(`input#Name`)
		if _, ok := control.Attr("aria-invalid"); ok {
			t.Fatal("unexpected aria-invalid on a valid field")
		}
		if _, ok := control.Attr("aria-describedby"); ok {
			t.Fatal("unexpected aria-describedby on a valid field")
		}
	})
}
