package panel

import (
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func TestSortPageTabsKeepsParentFirstThenUsesTabOrderAndLabel(t *testing.T) {
	parent := NewCustomPanelPage("Parent", "/parent").PageTabOrder(999)
	alpha := NewCustomPanelPage("Alpha", "/parent/alpha").PageTabOrder(20)
	beta := NewCustomPanelPage("Beta", "/beta").PageTabOrder(10)
	gamma := NewCustomPanelPage("Gamma", "/gamma").PageTabOrder(10)

	got := sortPageTabs([]IPanel.IPanelPageTab{parent, alpha, gamma, beta})
	want := []string{"Parent", "Beta", "Gamma", "Alpha"}
	for i, name := range want {
		if got[i].GetPageTabLabel() != name {
			t.Fatalf("tab %d = %q, want %q", i, got[i].GetPageTabLabel(), name)
		}
	}
}

func TestPanelPageTabNavigationShortcut(t *testing.T) {
	tab := IPanel.NewPanelPageTab("Details")
	tab.SetPageTabShortcut("Ctrl+Shift+D")

	shortcut := tab.GetPageTabShortcut()
	if shortcut == nil || !shortcut.Ctrl || !shortcut.Shift || shortcut.Key != "D" {
		t.Fatalf("unexpected shortcut: %#v", shortcut)
	}
}

func TestPanelPageTabCanHideShortcutHint(t *testing.T) {
	tab := IPanel.NewPanelPageTab("Details")
	tab.SetPageTabShortcut("Ctrl+D")
	tab.HidePageTabShortcutBool = true

	if !tab.IsPageTabShortcutHidden() {
		t.Fatal("expected page-tab shortcut hint to be hidden")
	}
	if tab.GetPageTabShortcut() == nil {
		t.Fatal("hiding the hint must not disable the shortcut")
	}
}

func TestPanelPageNavigationAndTabPresentationAreIndependent(t *testing.T) {
	navigationIcon := &icon.Icon{}
	tabIcon := &icon.Icon{}
	page := NewCustomPanelPage("Reports", "/reports").
		NavigationLabel("Sidebar reports").
		NavigationIcon(navigationIcon).
		NavigationOrder(40).
		PageTabLabel("Overview").
		PageTabIcon(tabIcon).
		PageTabOrder(5)

	if got := page.GetNavigationLabel(); got != "Sidebar reports" {
		t.Fatalf("navigation label = %q", got)
	}
	if got := page.GetPageTabLabel(); got != "Overview" {
		t.Fatalf("tab label = %q", got)
	}
	if page.GetNavigationIcon() != navigationIcon || page.GetPageTabIcon() != tabIcon {
		t.Fatal("navigation and tab icons were not stored independently")
	}
	if page.GetNavigationOrder() != 40 || page.GetPageTabOrder() != 5 {
		t.Fatal("navigation and tab orders were not stored independently")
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
