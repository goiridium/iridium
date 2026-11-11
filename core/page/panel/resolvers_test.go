package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/tools"
	"github.com/iridiumgo/iridium-icons/icon"
)

// Tabs of the same order keep the order they were registered in (gamma
// before beta), as the sidebar does; they were sorted by label.
func TestSortPageTabsKeepsParentFirstThenUsesTabOrderAndRegistration(t *testing.T) {
	IPanel.RegisterNavResolvers()
	parent := NewCustomPanelPage("Parent", "/parent").PageTabOrder(999)
	alpha := NewCustomPanelPage("Alpha", "/parent/alpha").PageTabOrder(20)
	beta := NewCustomPanelPage("Beta", "/beta").PageTabOrder(10)
	gamma := NewCustomPanelPage("Gamma", "/gamma").PageTabOrder(10)

	ctx := ctxPanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/parent", nil),
		httptest.NewRecorder(),
	)

	var tabs []*IPanel.PageTabConcrete
	for _, tab := range []IPanel.IPanelPageTab{parent, alpha, gamma, beta} {
		tabs = append(tabs, IPanel.ResolvePageTabConcrete(tab, ctx))
	}
	got := sortPageTabs(tabs)
	want := []string{"Parent", "Gamma", "Beta", "Alpha"}
	for i, name := range want {
		if got[i].Name != name {
			t.Fatalf("tab %d = %q, want %q", i, got[i].Name, name)
		}
	}
}

func TestPanelPageTabNavigationShortcut(t *testing.T) {
	tab := IPanel.NewPanelPageTab("Details")
	tab.SetPageTabShortcut("Ctrl+Shift+D")

	shortcut := tab.PageTabShortcutObj
	if shortcut == nil || !shortcut.Ctrl || !shortcut.Shift || shortcut.Key != "D" {
		t.Fatalf("unexpected shortcut: %#v", shortcut)
	}
}

func TestPanelPageTabCanHideShortcutHint(t *testing.T) {
	tab := IPanel.NewPanelPageTab("Details")
	tab.SetPageTabShortcut("Ctrl+D")
	tab.HidePageTabShortcutBool = true

	if !tab.HidePageTabShortcutBool {
		t.Fatal("expected page-tab shortcut hint to be hidden")
	}
	if tab.PageTabShortcutObj == nil {
		t.Fatal("hiding the hint must not disable the shortcut")
	}
}

func TestPanelPageNavigationAndTabPresentationAreIndependent(t *testing.T) {
	IPanel.RegisterNavResolvers()
	navigationIcon := &icon.Icon{}
	tabIcon := &icon.Icon{}
	page := NewCustomPanelPage("Reports", "/reports").
		NavigationLabel("Sidebar reports").
		NavigationIcon(navigationIcon).
		NavigationOrder(40).
		PageTabLabel("Overview").
		PageTabIcon(tabIcon).
		PageTabOrder(5)
	ctx := ctxPanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/reports", nil),
		httptest.NewRecorder(),
	)

	nav := page.ResolveNavElement(ctx)
	tab := page.ResolvePageTab(ctx)

	if got := nav.Label; got != "Sidebar reports" {
		t.Fatalf("navigation label = %q", got)
	}
	if got := tab.Name; got != "Overview" {
		t.Fatalf("tab label = %q", got)
	}
	if nav.Icon != navigationIcon || tab.IconObj != tabIcon {
		t.Fatal("navigation and tab icons were not stored independently")
	}
	if nav.Order != 40 || tab.Order != 5 {
		t.Fatal("navigation and tab orders were not stored independently")
	}
}

func TestBuildPageTabsResolvesDynamicTabMetadata(t *testing.T) {
	IPanel.RegisterNavResolvers()
	ctx := ctxPanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/parent", nil),
		httptest.NewRecorder(),
	)

	parent := NewCustomPanelPage("Parent", "/parent")
	alpha := NewCustomPanelPage("Alpha", "/parent/alpha").PageTabOrder(20)
	hidden := NewCustomPanelPage("Hidden", "/parent/{id}/hidden").PageTabOrder(30)

	parent.SetPageTabs([]IPanel.IPanelPageTab{parent, alpha, hidden})

	tools.SetFieldValue(&alpha.PageTabLabelStr, func(ctx *ctxPanel.PanelPage) string {
		return "Renamed"
	})
	tools.SetFieldValue(&alpha.PageTabOrderInt, func(ctx *ctxPanel.PanelPage) int {
		return 5
	})
	tools.SetFieldValue(&hidden.PageTabVisibleBool, func(ctx *ctxPanel.PanelPage) bool {
		return false
	})

	tabs, err := buildPageTabs(ctx, parent.GetPageTabs())
	if err != nil {
		t.Fatalf("build page tabs: %v", err)
	}
	if len(tabs) != 2 {
		t.Fatalf("tabs = %d, want 2 (hidden tab pruned)", len(tabs))
	}
	if tabs[0].Name != "Parent" {
		t.Errorf("first tab = %q, want parent first", tabs[0].Name)
	}
	if tabs[1].Name != "Renamed" {
		t.Errorf("second tab = %q, want resolved label %q", tabs[1].Name, "Renamed")
	}
}

// showingPanel stands in for a panel with ShowDeniedNavigation in the
// request context, as the panel puts itself there.
type showingPanel struct{}

func (showingPanel) ShowsDeniedNavigation() bool { return true }

// A sub-page's tab follows its CanAccess as the sidebar does: left out by
// default, greyed out and unlinked when shown (on the page or the panel). It
// used to stay a link to the access-denied error.
func TestBuildPageTabsLeavesOutOrLocksDeniedTabs(t *testing.T) {
	IPanel.RegisterNavResolvers()
	deny := func(*ctxPanel.PanelPage) bool { return false }
	parent := NewCustomPanelPage("Parent", "/parent")
	allowed := NewCustomPanelPage("Allowed", "/parent/allowed")
	denied := NewCustomPanelPage("Denied", "/parent/denied").CanAccess(deny)
	shown := NewCustomPanelPage("Shown", "/parent/shown").CanAccess(deny).ShowDeniedNavigation()
	parent.SetPageTabs([]IPanel.IPanelPageTab{parent, allowed, denied, shown})

	build := func(r *http.Request) map[string]PageTabConcrete {
		t.Helper()
		tabs, err := buildPageTabs(ctxPanel.NewPanelPageContext(r, httptest.NewRecorder()), parent.GetPageTabs())
		if err != nil {
			t.Fatalf("build page tabs: %v", err)
		}
		byName := map[string]PageTabConcrete{}
		for _, tab := range tabs {
			byName[tab.Name] = tab
		}
		return byName
	}

	tabs := build(httptest.NewRequest("GET", "/parent", nil))
	if _, ok := tabs["Denied"]; ok || len(tabs) != 3 {
		t.Fatalf("tabs = %v, want Parent, Allowed and Shown", tabs)
	}
	if tab := tabs["Shown"]; !tab.Locked || tab.URL != "" {
		t.Errorf("shown tab: locked %t, URL %q; want locked with no link", tab.Locked, tab.URL)
	}
	if tab := tabs["Allowed"]; tab.Locked || tab.URL == "" {
		t.Errorf("allowed tab: locked %t, URL %q; want a link", tab.Locked, tab.URL)
	}

	request := httptest.NewRequest("GET", "/parent", nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.Panel, showingPanel{}))
	if tab, ok := build(request)["Denied"]; !ok || !tab.Locked {
		t.Errorf("with the panel showing denied entries, Denied = %+v (present %t), want it locked", tab, ok)
	}
}

func TestNavigationFnVariantsResolveThroughBuilders(t *testing.T) {
	IPanel.RegisterNavResolvers()
	ctx := ctxPanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/events", nil),
		httptest.NewRecorder(),
	)

	page := NewCustomPanelPage("Events", "/events").
		NavigationLabelFn(func(*ctxPanel.PanelPage) string { return "Upcoming events" }).
		NavigationOrderFn(func(*ctxPanel.PanelPage) int { return 3 }).
		PageTabLabelFn(func(*ctxPanel.PanelPage) string { return "Live" }).
		NavigationHiddenFn(func(*ctxPanel.PanelPage) bool { return false })

	nav := page.ResolveNavElement(ctx)
	if nav.Label != "Upcoming events" {
		t.Errorf("resolved label = %q, want %q", nav.Label, "Upcoming events")
	}
	if nav.Order != 3 {
		t.Errorf("resolved order = %d, want 3", nav.Order)
	}
	if !nav.Visible {
		t.Error("NavigationHiddenFn returning false must keep the page visible")
	}
	if tab := page.ResolvePageTab(ctx); tab.Name != "Live" {
		t.Errorf("resolved tab label = %q, want %q", tab.Name, "Live")
	}

	hidden := NewCustomPanelPage("Hidden", "/hidden").
		NavigationHiddenFn(func(*ctxPanel.PanelPage) bool { return true })
	if hidden.ResolveNavElement(ctx).Visible {
		t.Error("NavigationHiddenFn returning true must hide the page")
	}
}

func TestResolveBasePanelPageCarriesNativeExtensions(t *testing.T) {
	header := templ.Raw(`<div data-header-component></div>`)
	definition := NewCustomPanelPage("Reports", "/reports").
		Attributes(templ.Attributes{"data-page": "reports"}).
		HeaderAttributes(templ.Attributes{"data-header": "reports"}).
		HeaderComponents(header)
	ctx := ctxPanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/reports", nil),
		httptest.NewRecorder(),
	)

	resolved, err := resolveBasePanelPage(ctx, definition.PanelPageResolvable)
	if err != nil {
		t.Fatalf("resolve panel page: %v", err)
	}
	if resolved.AttributesObj["data-page"] != "reports" || resolved.HeaderAttributesObj["data-header"] != "reports" {
		t.Fatal("resolved page lost native extension attributes")
	}
	if len(resolved.HeaderComponentsArr) != 1 || resolved.HeaderComponentsArr[0] == nil {
		t.Fatalf("resolved header components = %#v", resolved.HeaderComponentsArr)
	}
}
