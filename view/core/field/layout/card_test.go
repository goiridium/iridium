package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	corelayout "github.com/goiridium/iridium/core/field/layout"
)

func TestCardToggleBindsExpandedStateToAria(t *testing.T) {
	card := corelayout.NewCardConcrete("Details")
	card.LabelStr = "Details"
	card.CollapsibleBool = true

	var rendered bytes.Buffer
	if err := NewCard(card).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render card: %v", err)
	}

	if !strings.Contains(rendered.String(), `:aria-expanded="expanded ? 'true' : 'false'"`) {
		t.Fatalf("expected collapsible card toggle to bind aria-expanded to Alpine state, got %s", rendered.String())
	}
	// The toggle shows only a chevron: the card's heading names it.
	if !strings.Contains(rendered.String(), `data-form-card-toggle aria-label="Details"`) {
		t.Errorf("the card toggle has no name: %s", rendered.String())
	}
}

// StartCollapsed decides whether a collapsible card starts closed. The view
// used "collapsible" instead, so every collapsible card started closed and
// StartCollapsed did nothing.
func TestCollapsibleCardStartsOpenUnlessStartCollapsed(t *testing.T) {
	for _, c := range []struct {
		name                        string
		collapsible, startCollapsed bool
		want                        string
	}{
		{"plain card", false, false, `data-expanded="true"`},
		{"collapsible card", true, false, `data-expanded="true"`},
		{"collapsible card started collapsed", true, true, `data-expanded="false"`},
	} {
		card := corelayout.NewCardConcrete("Details")
		card.CollapsibleBool = c.collapsible
		card.StartCollapsedBool = c.startCollapsed
		var rendered bytes.Buffer
		if err := NewCard(card).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("%s: render: %v", c.name, err)
		}
		if !strings.Contains(rendered.String(), c.want) {
			t.Errorf("%s: want %s in %s", c.name, c.want, rendered.String())
		}
	}
}

// RightHeader on a stacked card set data-header-position="right", whose
// row-reverse flex direction turned the card's column into a row: the header sat beside
// the content (seen in Chromium). The position applies to lateral cards only.
func TestHeaderPositionAppliesToLateralCardsOnly(t *testing.T) {
	for _, c := range []struct {
		name          string
		inline, aside bool
		want          bool
	}{
		{"stacked", false, false, false},
		{"inline", true, false, true},
		{"aside", false, true, true},
	} {
		card := corelayout.NewCardConcrete("Details")
		card.HeaderPositionStr = "right"
		card.InlineBool, card.AsideBool = c.inline, c.aside
		var rendered bytes.Buffer
		if err := NewCard(card).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render card: %v", err)
		}
		if got := strings.Contains(rendered.String(), `data-header-position="right"`); got != c.want {
			t.Errorf("%s card: data-header-position rendered = %v, want %v", c.name, got, c.want)
		}
	}
}

// The line under a stacked card's header was drawn without one too, along the
// card's top edge.
func TestCardWithoutHeaderHasNoHeaderLine(t *testing.T) {
	for _, noHeader := range []bool{false, true} {
		card := corelayout.NewCardConcrete("Details")
		card.NoHeaderBool = noHeader

		var rendered bytes.Buffer
		if err := NewCard(card).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render card: %v", err)
		}

		html := rendered.String()
		if got := strings.Contains(html, "data-form-card-header"); got == noHeader {
			t.Errorf("NoHeader(%v): header shown: %v", noHeader, got)
		}
		if got := strings.Contains(html, "data-form-card-border"); got == noHeader {
			t.Errorf("NoHeader(%v): header line shown: %v", noHeader, got)
		}
	}
}
