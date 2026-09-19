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

func TestFirstChildNavigationGroupRendersLinkAndSeparateToggle(t *testing.T) {
	group := &coreNav.NavLinkGroup{
		Link: &coreNav.NavLink{
			Name:      "Events",
			URL:       "/events/upcoming",
			Navigable: true,
		},
	}

	var rendered bytes.Buffer
	if err := NavLinkGroupTrigger(group, templ.SafeURL(group.Link.URL)).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render group trigger: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `href="/events/upcoming"`) {
		t.Fatalf("expected first-child link, got %s", html)
	}
	if !strings.Contains(html, `aria-label="Toggle sub-pages"`) {
		t.Fatalf("expected a separate disclosure toggle, got %s", html)
	}
}

func TestExternalNavigationGroupRendersNativeAnchor(t *testing.T) {
	group := &coreNav.NavLinkGroup{
		Link: &coreNav.NavLink{
			Name:      "Docs",
			URL:       "https://example.com/docs",
			Navigable: true,
			External:  true,
		},
	}

	var rendered bytes.Buffer
	if err := NavLinkGroupTrigger(group, templ.SafeURL(group.Link.URL)).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render external group: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `href="https://example.com/docs"`) {
		t.Fatalf("expected external href, got %s", html)
	}
	for _, forbidden := range []string{"hx-get=", "hx-boost", "hx-push-url", "hx-target", "hx-swap"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("external group must use browser navigation (contains %q): %s", forbidden, html)
		}
	}
}

func TestNavigationLeafRendersCanonicalHref(t *testing.T) {
	link := &coreNav.NavLink{
		Name:      "Appointments",
		URL:       "/admin/appointments",
		Visible:   true,
		Navigable: true,
	}

	var rendered bytes.Buffer
	if err := NavLink(link).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render navigation link: %v", err)
	}
	if !strings.Contains(rendered.String(), `href="/admin/appointments"`) {
		t.Fatalf("expected canonical href, got %s", rendered.String())
	}
}

func TestExternalNavigationLeafRendersNativeAnchor(t *testing.T) {
	link := &coreNav.NavLink{
		Name:      "Docs",
		URL:       "https://example.com/docs",
		Visible:   true,
		Navigable: true,
		External:  true,
	}

	var rendered bytes.Buffer
	if err := NavLink(link).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render external link: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `href="https://example.com/docs"`) {
		t.Fatalf("expected external href, got %s", html)
	}
	for _, forbidden := range []string{"hx-get=", "hx-boost", "hx-push-url", "hx-target", "hx-swap"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("external link must use browser navigation (contains %q): %s", forbidden, html)
		}
	}
}

func TestLockedLeafRendersGreyedOutWithoutLink(t *testing.T) {
	link := &coreNav.NavLink{
		Name:      "Admin Only",
		URL:       "/admin/admin-only",
		Visible:   true,
		Navigable: true,
		Locked:    true,
	}

	var rendered bytes.Buffer
	if err := NavLink(link).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render navigation link: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `data-sidebar-locked`) {
		t.Fatalf("expected the locked marker, got %s", html)
	}
	if !strings.Contains(html, `aria-disabled="true"`) {
		t.Fatalf("expected aria-disabled, got %s", html)
	}
	for _, forbidden := range []string{"href=", "hx-get=", "hx-boost"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("locked link must not be clickable (contains %q): %s", forbidden, html)
		}
	}
}

func TestLockedNavigableGroupTriggerStaysExpandableWithoutLink(t *testing.T) {
	group := &coreNav.NavLinkGroup{
		Link: &coreNav.NavLink{
			Name:      "Events",
			URL:       "/events/upcoming",
			Navigable: true,
			Locked:    true,
		},
	}

	var rendered bytes.Buffer
	if err := NavLinkGroupTrigger(group, templ.SafeURL(group.Link.URL)).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render group trigger: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `<button type="button" data-sidebar-link`) {
		t.Fatalf("expected a toggle-only button for the locked group, got %s", html)
	}
	if !strings.Contains(html, `data-sidebar-locked`) {
		t.Fatalf("expected the locked marker, got %s", html)
	}
	for _, forbidden := range []string{"href=", "hx-get=", "hx-boost"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("locked group must not link anywhere (contains %q): %s", forbidden, html)
		}
	}
	if !strings.Contains(html, `@click.stop.prevent="toggle"`) {
		t.Fatalf("locked group must keep expanding its children: %s", html)
	}
}

func TestFlyoutStartsWithItsGroupName(t *testing.T) {
	group := &coreNav.NavLinkGroup{
		Link: &coreNav.NavLink{Name: "Events", Key: "/events"},
		SubGroups: []*coreNav.NavLinkGroup{{
			Link: &coreNav.NavLink{Name: "Upcoming", URL: "/events/upcoming", Visible: true, Navigable: true},
		}},
	}

	var rendered bytes.Buffer
	if err := NavLinkGroup(group).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render navigation group: %v", err)
	}
	html := rendered.String()
	header := strings.Index(html, `<div data-flyout-header>Events</div>`)
	list := strings.Index(html, `<ul data-flyout-list>`)
	if header < 0 || list < 0 || header > list {
		t.Fatalf("expected the Events flyout header before its links: %s", html)
	}
}

func TestNavigationGroupExpansionTracksTheActiveBranch(t *testing.T) {
	group := &coreNav.NavLinkGroup{
		Link: &coreNav.NavLink{Name: "Events", Key: "/events"},
		SubGroups: []*coreNav.NavLinkGroup{{
			Link: &coreNav.NavLink{Name: "Upcoming", URL: "/events/upcoming", Visible: true, Navigable: true},
		}},
	}

	var rendered bytes.Buffer
	if err := NavLinkGroup(group).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render navigation group: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `x-effect="if (isActiveBranch()) expanded = true"`) {
		t.Fatalf("expected the active branch to open without overwriting manual expansion: %s", html)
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
