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
