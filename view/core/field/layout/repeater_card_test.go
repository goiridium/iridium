package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/core/field/layout/repeater"
)

func TestRepeaterCardQuotesOpaqueSortItemIDs(t *testing.T) {
	card := repeater.NewRepeaterCardConcrete("Contacts")
	card.Index = 1
	card.SetRepeaterItemID("b3748589aab63664c15d91b1bc012d67")

	var rendered bytes.Buffer
	if err := NewRepeaterCard(card).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render repeater card: %v", err)
	}

	markup := rendered.String()
	if !strings.Contains(markup, `x-sort:item="&#34;b3748589aab63664c15d91b1bc012d67&#34;"`) {
		t.Fatalf("expected x-sort:item to contain a quoted string expression, got %s", markup)
	}
}

// The card's drag handle, duplicate and remove buttons showed only an icon
// and had no accessible name.
func TestRepeaterCardButtonsHaveNames(t *testing.T) {
	card := repeater.NewRepeaterCardConcrete("Contacts")
	card.ReorderableBool = true
	card.DuplicableBool = true
	card.DeletableBool = true
	card.SetRepeaterItemID("item-a")

	var rendered bytes.Buffer
	if err := NewRepeaterCard(card).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render repeater card: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(rendered.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for selector, want := range map[string]string{
		"[data-repeater-handle]":    "Drag to reorder item, or use the up and down arrows",
		"[data-repeater-duplicate]": "Duplicate item",
		"[data-repeater-remove]":    "Remove item",
	} {
		button := doc.Find(selector)
		if button.Length() != 1 {
			t.Errorf("%s: %d buttons", selector, button.Length())
			continue
		}
		if got, _ := button.Attr("aria-label"); got != want {
			t.Errorf("%s aria-label = %q, want %q", selector, got, want)
		}
	}
}

// Collapsible promised a toggle on each card that folds its content, but no
// view read it: the markup was the same with and without it.
func TestCollapsibleRepeaterCardFoldsItsContent(t *testing.T) {
	render := func(collapsible bool) string {
		card := repeater.NewRepeaterCardConcrete("Contacts")
		card.CollapsibleBool = collapsible
		card.SetRepeaterItemID("item-a")
		var rendered bytes.Buffer
		if err := NewRepeaterCard(card).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render repeater card: %v", err)
		}
		return rendered.String()
	}

	collapsible := render(true)
	for _, want := range []string{
		`x-data="global_form_card"`, `data-expanded="true"`, `data-repeater-toggle`,
		`:aria-expanded="expanded ? 'true' : 'false'"`, `x-show="expanded"`, `x-collapse`,
	} {
		if !strings.Contains(collapsible, want) {
			t.Errorf("a collapsible card has no %s: %s", want, collapsible)
		}
	}
	// The collapse runs on a plain wrapper: on the padded content grid the
	// close stalled at the padding and then snapped shut.
	if !strings.Contains(collapsible, `<div data-repeater-collapse x-show="expanded" x-collapse>`) {
		t.Errorf("a collapsible card doesn't fold through a plain wrapper: %s", collapsible)
	}
	if content := collapsible[strings.Index(collapsible, "<div data-repeater-content"):]; strings.Contains(content[:strings.Index(content, ">")], "x-collapse") {
		t.Errorf("the padded content grid carries x-collapse: %s", collapsible)
	}
	if plain := render(false); strings.Contains(plain, "data-repeater-toggle") || strings.Contains(plain, "x-collapse") {
		t.Errorf("a card that isn't collapsible folds: %s", plain)
	}
}
