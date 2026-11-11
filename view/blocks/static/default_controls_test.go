package static_test

import (
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	viewstatic "github.com/goiridium/iridium/view/blocks/static"
)

func TestDefaultControlsExplainTheirActions(t *testing.T) {
	viewdefaults.RegisterDefaultViews()

	tests := []struct {
		name    string
		control templ.Component
		tooltip string
	}{
		{name: "theme switcher", control: viewstatic.ThemeSwitcher(), tooltip: "Switch between light and dark mode"},
		{name: "sidebar collapser", control: viewstatic.SidebarCollapser(), tooltip: "Collapse or expand the sidebar"},
		{name: "sidebar switcher", control: viewstatic.SidebarSwitcher(), tooltip: "Move navigation between the sidebar and top bar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output strings.Builder
			if err := tt.control.Render(context.Background(), &output); err != nil {
				t.Fatalf("render control: %v", err)
			}
			if !strings.Contains(output.String(), tt.tooltip) {
				t.Errorf("expected tooltip %q, got %s", tt.tooltip, output.String())
			}
		})
	}
}

func TestSidebarSwitcherIsHiddenBelowTheDesktopBreakpoint(t *testing.T) {
	viewdefaults.RegisterDefaultViews()

	var output strings.Builder
	if err := viewstatic.SidebarSwitcher().Render(context.Background(), &output); err != nil {
		t.Fatalf("render sidebar switcher: %v", err)
	}
	if !strings.Contains(output.String(), `class="hidden md:flex"`) {
		t.Fatalf("expected sidebar switcher to be hidden on mobile, got %s", output.String())
	}
}

// The header's icon buttons had no accessible name: screen readers announced
// them as "button".
func TestDefaultIconControlsHaveNames(t *testing.T) {
	viewdefaults.RegisterDefaultViews()

	tests := []struct {
		name    string
		control templ.Component
		want    string
	}{
		{name: "theme switcher", control: viewstatic.ThemeSwitcher(), want: "Switch between light and dark mode"},
		{name: "sidebar collapser", control: viewstatic.SidebarCollapser(), want: "Collapse or expand the sidebar"},
		{name: "sidebar switcher", control: viewstatic.SidebarSwitcher(), want: "Move navigation between the sidebar and top bar"},
		{name: "notifications bell", control: viewstatic.DatabaseNotificationTrigger(), want: "Open notifications"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output strings.Builder
			if err := tt.control.Render(context.Background(), &output); err != nil {
				t.Fatalf("render control: %v", err)
			}
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(output.String()))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			buttons := doc.Find("button")
			if buttons.Length() != 1 {
				t.Fatalf("rendered %d buttons", buttons.Length())
			}
			if got, _ := buttons.Attr("aria-label"); got != tt.want {
				t.Errorf("aria-label = %q, want %q", got, tt.want)
			}
		})
	}
}
