package panel_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
)

// navLocks resolves the panel's sidebar for one request and maps each top
// level entry's name to whether it is locked.
func navLocks(t *testing.T, p *panel.Panel) map[string]bool {
	t.Helper()
	concrete := p.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil))
	navBar := concrete.GetNavBar()
	if navBar == nil {
		t.Fatal("Resolve did not build the navigation bar")
	}
	byName := make(map[string]bool)
	for _, group := range navBar.Links {
		byName[group.Link.Name] = group.Link.Locked
	}
	return byName
}

// TestPanelResolveLeavesDeniedPagesOut exercises the full wiring: CanAccess
// predicates are evaluated during Panel.Resolve and a denied page leaves the
// sidebar, unless it asks to be shown greyed out (ShowDeniedNavigation).
// Denied pages used to stay in every user's sidebar, greyed out.
func TestPanelResolveLeavesDeniedPagesOut(t *testing.T) {
	defaults.RegisterDefaultViews()
	deny := func(*ctxPanel.PanelPage) bool { return false }

	allowed := pagepanel.NewCustomPanelPage("Allowed", "/allowed").
		CanAccess(func(*ctxPanel.PanelPage) bool { return true })
	denied := pagepanel.NewCustomPanelPage("Denied", "/denied").CanAccess(deny)
	shown := pagepanel.NewCustomPanelPage("Shown", "/shown").CanAccess(deny).ShowDeniedNavigation()
	hidden := pagepanel.NewCustomPanelPage("Hidden", "/hidden").NavigationHidden()

	byName := navLocks(t, panel.NewPanel(http.NewServeMux()).PanelItems(allowed, denied, shown, hidden))
	if len(byName) != 2 || byName["Allowed"] || !byName["Shown"] {
		t.Fatalf("nav links (name: locked) = %v, want Allowed unlocked and Shown locked only", byName)
	}
}

// With the panel's ShowDeniedNavigation every denied page stays in the
// sidebar, greyed out; NavigationHidden still removes a page.
func TestPanelShowDeniedNavigationGreysOutDeniedPages(t *testing.T) {
	defaults.RegisterDefaultViews()

	allowed := pagepanel.NewCustomPanelPage("Allowed", "/allowed")
	denied := pagepanel.NewCustomPanelPage("Denied", "/denied").
		CanAccess(func(*ctxPanel.PanelPage) bool { return false })
	hidden := pagepanel.NewCustomPanelPage("Hidden", "/hidden").
		CanAccess(func(*ctxPanel.PanelPage) bool { return false }).
		NavigationHidden()

	byName := navLocks(t, panel.NewPanel(http.NewServeMux()).ShowDeniedNavigation().PanelItems(allowed, denied, hidden))
	if len(byName) != 2 || byName["Allowed"] || !byName["Denied"] {
		t.Fatalf("nav links (name: locked) = %v, want Allowed unlocked and Denied locked only", byName)
	}
}

// TestPanelResolveNavBarIsStableAcrossRenders verifies the nav bar is built
// per shell render and reused: a second render with the same predicate result
// stays consistent, and navigation itself never re-resolves the bar — only
// full loads and nav-refresh swaps do.
func TestPanelResolveNavBarIsStableAcrossRenders(t *testing.T) {
	defaults.RegisterDefaultViews()

	page := pagepanel.NewCustomPanelPage("Dashboard", "/dashboard")
	p := panel.NewPanel(http.NewServeMux()).PanelItems(page)

	first := p.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil)).GetNavBar()
	second := p.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil)).GetNavBar()

	if len(first.Links) != 1 || len(second.Links) != 1 {
		t.Fatalf("expected one nav link per render, got %d and %d", len(first.Links), len(second.Links))
	}
	if first.Links[0].Link.Name != "Dashboard" || second.Links[0].Link.Name != "Dashboard" {
		t.Fatalf("nav link = %q / %q, want Dashboard", first.Links[0].Link.Name, second.Links[0].Link.Name)
	}
}
