package navigation

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	coreNav "github.com/iridiumgo/iridium/core/layout/navigation"
)

func TestNavigationOnlyGroupRendersAsAnExpandButton(t *testing.T) {
	group := &coreNav.NavLinkGroup{
		Link: &coreNav.NavLink{
			Name:      "Settings",
			Navigable: false,
		},
	}

	var rendered bytes.Buffer
	if err := NavLinkGroupTrigger(group, templ.SafeURL("")).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render group trigger: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `<button type="button" data-sidebar-link`) {
		t.Fatalf("expected expand button, got %s", html)
	}
	if strings.Contains(html, "href=") || strings.Contains(html, "hx-get=") {
		t.Fatalf("navigation-only group must not render a page link: %s", html)
	}
	if !strings.Contains(html, `@click.stop.prevent="toggle"`) {
		t.Fatalf("expected the group row to toggle its children: %s", html)
	}
}

func TestNavigationTooltipOnlyRendersForTopLevelLinks(t *testing.T) {
	tests := []struct {
		name        string
		depth       int
		wantTooltip bool
	}{
		{name: "top level", depth: 0, wantTooltip: true},
		{name: "nested", depth: 1, wantTooltip: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := &coreNav.NavLink{
				Name:      "Reports",
				URL:       "/reports",
				Tooltip:   "Reports tooltip",
				Depth:     tt.depth,
				Visible:   true,
				Navigable: true,
			}
			var rendered bytes.Buffer
			if err := NavLink(link).Render(context.Background(), &rendered); err != nil {
				t.Fatalf("render link: %v", err)
			}
			hasTooltip := strings.Contains(rendered.String(), `data-tooltip-mini-only="true"`)
			if hasTooltip != tt.wantTooltip {
				t.Fatalf("tooltip rendered = %t, want %t: %s", hasTooltip, tt.wantTooltip, rendered.String())
			}
		})
	}
}
