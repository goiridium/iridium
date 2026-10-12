package blocks

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	coreblocks "github.com/iridiumgo/iridium/core/blocks"
)

func renderButton(t *testing.T, button *coreblocks.ButtonConcrete) *goquery.Selection {
	t.Helper()
	var rendered bytes.Buffer
	if err := NewButton(button).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(rendered.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return doc.Find("button, a").First()
}

// The Button block rendered <button> without a type, so inside a form every
// action button was a submit button: clicking it, or pressing Enter in a
// field before it, submitted the form.
func TestActionButtonsDoNotSubmitTheirForm(t *testing.T) {
	plain := renderButton(t, coreblocks.NewButton("Export"))
	if got, _ := plain.Attr("type"); got != "button" {
		t.Errorf("type = %q, want button", got)
	}

	submit := coreblocks.NewButton("Save").SetAttributes(map[string]any{"type": "submit"})
	var rendered bytes.Buffer
	if err := NewButton(submit).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render: %v", err)
	}
	if count := strings.Count(rendered.String(), "type="); count != 1 || !strings.Contains(rendered.String(), `type="submit"`) {
		t.Errorf("the app's type was not kept alone: %s", rendered.String())
	}

	link := coreblocks.NewButton("Home")
	link.IsHTMLLinkBool = true
	if _, ok := renderButton(t, link).Attr("type"); ok {
		t.Error("a link was given a button type")
	}
}

// A button that shows only an icon had no accessible name: its tooltip is
// shown on hover and focus but isn't part of the button.
func TestIconOnlyButtonsAreNamedByTheirTooltip(t *testing.T) {
	t.Run("icon only, with a tooltip", func(t *testing.T) {
		button := coreblocks.NewButton("Sidebar").SetIcon(icons.PanelLeft).SetTooltip("Collapse the sidebar").IconButton()
		if got, _ := renderButton(t, button).Attr("aria-label"); got != "Collapse the sidebar" {
			t.Errorf("aria-label = %q, want the tooltip", got)
		}
	})

	t.Run("icon only link", func(t *testing.T) {
		button := coreblocks.NewButton("Home").SetIcon(icons.PanelLeft).SetTooltip("Go home").IconButton()
		button.IsHTMLLinkBool = true
		element := renderButton(t, button)
		if goquery.NodeName(element) != "a" {
			t.Fatalf("rendered %s, want a link", goquery.NodeName(element))
		}
		if got, _ := element.Attr("aria-label"); got != "Go home" {
			t.Errorf("aria-label = %q, want the tooltip", got)
		}
	})

	t.Run("a visible label names the button", func(t *testing.T) {
		button := coreblocks.NewButton("Export").SetIcon(icons.PanelLeft).SetTooltip("Download a CSV file")
		if _, ok := renderButton(t, button).Attr("aria-label"); ok {
			t.Error("a labelled button was given an aria-label")
		}
	})

	t.Run("the app's own name is kept", func(t *testing.T) {
		button := coreblocks.NewButton("Bell").SetIcon(icons.Bell).SetTooltip("Tooltip").IconButton().
			SetAttributes(map[string]any{"aria-label": "Open notifications"})
		element := renderButton(t, button)
		if got, _ := element.Attr("aria-label"); got != "Open notifications" {
			t.Errorf("aria-label = %q, want the app's", got)
		}
		var rendered bytes.Buffer
		_ = NewButton(button).Component().Render(context.Background(), &rendered)
		if count := strings.Count(rendered.String(), "aria-label="); count != 1 {
			t.Errorf("aria-label rendered %d times", count)
		}
	})
}

// NewButton takes its argument as the label, and the view rendered an empty
// name attribute for a button with no name.
func TestAnUnnamedButtonHasNoNameAttribute(t *testing.T) {
	if _, ok := renderButton(t, coreblocks.NewButton("Export")).Attr("name"); ok {
		t.Error("an unnamed button renders a name attribute")
	}
	named := coreblocks.NewButton("Export")
	named.NameStr = "export"
	if got, _ := renderButton(t, named).Attr("name"); got != "export" {
		t.Errorf("name = %q, want export", got)
	}
}
