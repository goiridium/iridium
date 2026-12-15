package pages_test

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/core/page/pages"
)

// These tests render nav elements with the navigation package, which imports
// pages, so they live outside the package.

// navContext builds a request-scoped panel page context and registers the nav
// element resolvers.
func navContext() *ctxpanel.PanelPage {
	pages.RegisterNavResolvers()
	return ctxpanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/admin", nil),
		httptest.NewRecorder(),
	)
}

func TestPanelNavLinkBuildsPrefixedURLByDefault(t *testing.T) {
	link := pages.NewPanelNavLink("Reports", "reports/live")

	if !link.IsNavigable() {
		t.Fatal("expected the link to render as a navigable nav item")
	}

	navGroup := navigation.NewNavLinkGroup("/admin", link, navContext())
	if got, want := navGroup.Link.URL, "/admin/reports/live"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
	if !navGroup.Link.Navigable {
		t.Fatal("expected the link to remain navigable in the nav bar")
	}
}

func TestPanelNavLinkFullURLUsesDestinationVerbatim(t *testing.T) {
	link := pages.NewPanelNavLink("Docs", "https://example.com/docs").FullURL()

	navGroup := navigation.NewNavLinkGroup("/admin", link, navContext())
	if got, want := navGroup.Link.URL, "https://example.com/docs"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
}

func TestPanelNavLinkFullURLCoversAbsolutePaths(t *testing.T) {
	link := pages.NewPanelNavLink("Audit", "/audit").FullURL()

	navGroup := navigation.NewNavLinkGroup("/admin", link, navContext())
	if got, want := navGroup.Link.URL, "/audit"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
}

func TestPanelNavLinkURLSetterOverridesDestination(t *testing.T) {
	link := pages.NewPanelNavLink("Reports", "reports/live").URL("reports/archive")

	navGroup := navigation.NewNavLinkGroup("/admin", link, navContext())
	if got, want := navGroup.Link.URL, "/admin/reports/archive"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
}

func TestPanelNavGroupCanNavigateToFirstVisibleChildByNavigationOrder(t *testing.T) {
	later := pages.NewCustomPanelPage("Later", "/later").NavOrder(20)
	first := pages.NewCustomPanelPage("First", "/first").NavOrder(10)
	group := pages.NewPanelNavGroup("Events").
		NavigateToFirstChild().
		Children(later, first)
	group.NestUnder("")

	navGroup := navigation.NewNavLinkGroup("/admin", group, navContext())
	navGroup.Sort()

	if !navGroup.Link.Navigable {
		t.Fatal("expected the opted-in navigation group to render as a link")
	}
	if got, want := navGroup.Link.URL, "/admin/events/first"; got != want {
		t.Fatalf("group destination = %q, want %q", got, want)
	}
}

func TestPanelNavGroupSkipsLockedFirstChild(t *testing.T) {
	locked := pages.NewCustomPanelPage("Locked", "/locked").
		NavOrder(10).
		Authorize(auth.AllowWhen(func(*ctxpanel.PanelPage) bool { return false }))
	allowed := pages.NewCustomPanelPage("Allowed", "/allowed").NavOrder(20)
	group := pages.NewPanelNavGroup("Events").
		NavigateToFirstChild().
		Children(locked, allowed)
	group.NestUnder("")

	navGroup := navigation.NewNavLinkGroup("/admin", group, navContext())
	navGroup.Sort()

	if got, want := navGroup.Link.URL, "/admin/events/allowed"; got != want {
		t.Fatalf("group destination = %q, want %q", got, want)
	}
}

func TestPanelNavGroupNavigatesThroughFirstOrderedNestedGroup(t *testing.T) {
	direct := pages.NewCustomPanelPage("Direct", "/direct").NavOrder(20)
	nestedPage := pages.NewCustomPanelPage("Nested", "/nested")
	nested := pages.NewPanelNavGroup("Earlier").NavOrder(10).Children(nestedPage)
	group := pages.NewPanelNavGroup("Events").
		NavigateToFirstChild().
		Children(direct, nested)
	group.NestUnder("")

	navGroup := navigation.NewNavLinkGroup("/admin", group, navContext())
	navGroup.Sort()

	if got, want := navGroup.Link.URL, "/admin/events/earlier/nested"; got != want {
		t.Fatalf("group destination = %q, want %q", got, want)
	}
}
