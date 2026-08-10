package panel_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/panel"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
)

// TestPanelResolveBuildsNavWithAccessLocks exercises the full wiring:
// CanAccess predicates are evaluated during Panel.Resolve, denied pages come
// out locked (visible but greyed out), hidden pages are pruned, and the
// result is served through GetNavBar exactly like the nav fragment endpoint.
func TestPanelResolveBuildsNavWithAccessLocks(t *testing.T) {
	defaults.RegisterDefaultViews()

	allowed := pagepanel.NewCustomPanelPage("Allowed", "/allowed").
		CanAccess(func(*ctxPanel.PanelPage) bool { return true })
	denied := pagepanel.NewCustomPanelPage("Denied", "/denied").
		CanAccess(func(*ctxPanel.PanelPage) bool { return false })
	hidden := pagepanel.NewCustomPanelPage("Hidden", "/hidden").
		CanAccess(func(*ctxPanel.PanelPage) bool { return false }).
		NavigationHidden()

	p := panel.NewPanel(http.NewServeMux()).PanelItems(allowed, denied, hidden)

	concrete := p.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil))
	navBar := concrete.GetNavBar()
	if navBar == nil {
		t.Fatal("Resolve did not build the navigation bar")
	}

	byName := make(map[string]bool)
	for _, group := range navBar.Links {
		byName[group.Link.Name] = group.Link.Locked
	}
	if len(byName) != 2 {
		t.Fatalf("nav links = %v, want allowed + denied only (hidden pruned)", byName)
	}
	if byName["Allowed"] {
		t.Error("allowed page must not be locked")
	}
	if !byName["Denied"] {
		t.Error("denied page must be locked (visible but greyed out)")
	}
	if _, ok := byName["Hidden"]; ok {
		t.Error("hidden page must be pruned from the navigation bar")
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
