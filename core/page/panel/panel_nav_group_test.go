package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type trackingPanelPage struct {
	*CustomPanelPage
	registered bool
}

// navTestCtx builds a request-scoped panel page context for nav tests and
// ensures the nav element resolvers are registered.
func navTestCtx() *ctxPanel.PanelPage {
	IPanel.RegisterNavResolvers()
	return ctxPanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/admin", nil),
		httptest.NewRecorder(),
	)
}

func (p *trackingPanelPage) RegisterRoutes(wrapper.IMux) {
	p.registered = true
}

func TestPanelNavGroupNestsAndRegistersPagesWithoutItsOwnRoute(t *testing.T) {
	child := &trackingPanelPage{CustomPanelPage: NewCustomPanelPage("Audit Log", "/audit-log")}
	group := NewPanelNavGroup("Settings").Children(child)
	group.NestUnder("")

	if group.IsNavigable() {
		t.Fatal("navigation group must not expose a page link")
	}
	if got, want := group.GetSlug(), "/settings"; got != want {
		t.Fatalf("group slug = %q, want %q", got, want)
	}
	if got, want := child.GetSlug(), "/settings/audit-log"; got != want {
		t.Fatalf("child slug = %q, want %q", got, want)
	}

	group.RegisterRoutes(wrapper.NewGeneralMux(http.NewServeMux()))
	if !child.registered {
		t.Fatal("expected the group to register its child page")
	}
}

func TestPanelNavGroupNavigationMetadata(t *testing.T) {
	group := NewPanelNavGroup("Settings").
		Slug("configuration").
		NavigationLabel("Configuration").
		NavigationTooltip("Application configuration").
		NavigationGroup("Administration").
		NavigationOrder(12)

	if got, want := group.GetSlug(), "/configuration"; got != want {
		t.Fatalf("slug = %q, want %q", got, want)
	}
	concrete := group.ResolveNavElement(navTestCtx())
	if got, want := concrete.Label, "Configuration"; got != want {
		t.Fatalf("label = %q, want %q", got, want)
	}
	if got, want := concrete.Group, "Administration"; got != want {
		t.Fatalf("navigation group = %q, want %q", got, want)
	}
	if got, want := concrete.Order, 12; got != want {
		t.Fatalf("navigation order = %d, want %d", got, want)
	}
	if !concrete.HasTooltip || concrete.Tooltip != "Application configuration" {
		t.Fatalf("unexpected tooltip: %q", concrete.Tooltip)
	}
}

func TestPanelNavGroupPagesShareSiblingPageTabs(t *testing.T) {
	upcoming := NewCustomPanelPage("Upcoming", "/upcoming")
	onAir := NewCustomPanelPage("On Air", "/on-air")
	asRun := NewCustomPanelPage("As Run", "/as-run").PageTabHidden()
	group := NewPanelNavGroup("Events").Children(upcoming, onAir, asRun)

	ctx := navTestCtx()
	for _, child := range group.ChildrenArr {
		page := child.(IPanel.IPanelPage)
		tabs := page.GetPageTabs()
		if len(tabs) != 3 {
			t.Fatalf("%q received %d tabs, want 3", IPanel.ResolvePageTabConcrete(tabs[0], ctx).Name, len(tabs))
		}
		if tabs[0] != upcoming || tabs[1] != onAir || tabs[2] != asRun {
			t.Fatalf("%q received an unexpected sibling tab set", IPanel.ResolvePageTabConcrete(tabs[0], ctx).Name)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/events/upcoming", nil)
	ctx = ctxPanel.NewPanelPageContext(request, httptest.NewRecorder())
	group.NestUnder("")
	tabs, err := buildPageTabs(ctx, upcoming.GetPageTabs())
	if err != nil {
		t.Fatalf("build tabs: %v", err)
	}
	if len(tabs) != 2 {
		t.Fatalf("rendered %d tabs, want 2 visible tabs", len(tabs))
	}
	if tabs[0].Name != "Upcoming" || tabs[1].Name != "On Air" {
		t.Fatalf("unexpected rendered tabs: %#v", tabs)
	}
}

func TestPanelNavGroupWithOnePageDoesNotRenderAOneItemTabStrip(t *testing.T) {
	page := NewCustomPanelPage("Only Page", "/only")
	NewPanelNavGroup("Group").Children(page)

	if len(page.GetPageTabs()) != 0 {
		t.Fatal("expected a single grouped page to omit the page-tab strip")
	}
}

func TestPanelNavGroupsCanNestPagesAndGroupsTogether(t *testing.T) {
	upcoming := NewCustomPanelPage("Upcoming", "/upcoming")
	onAir := NewCustomPanelPage("On Air", "/on-air")
	asRun := NewCustomPanelPage("As Run", "/as-run")
	audit := NewCustomPanelPage("Audit", "/audit")
	history := NewPanelNavGroup("History").Children(asRun, audit)
	events := NewPanelNavGroup("Events").Children(upcoming, history, onAir)
	events.NestUnder("")

	if got, want := history.GetSlug(), "/events/history"; got != want {
		t.Fatalf("nested group slug = %q, want %q", got, want)
	}
	if got, want := asRun.GetSlug(), "/events/history/as-run"; got != want {
		t.Fatalf("nested page slug = %q, want %q", got, want)
	}
	children := events.GetNavigationChildren()
	if len(children) != 3 || children[0] != upcoming || children[1] != history || children[2] != onAir {
		t.Fatal("expected mixed direct children to retain their navigation hierarchy")
	}
	if tabs := upcoming.GetPageTabs(); len(tabs) != 2 || tabs[0] != upcoming || tabs[1] != onAir {
		t.Fatal("expected only direct page siblings in the outer tab strip")
	}
	if tabs := asRun.GetPageTabs(); len(tabs) != 2 || tabs[0] != asRun || tabs[1] != audit {
		t.Fatal("expected the nested group to own its direct page tab strip")
	}
}

func TestPanelNavGroupRegistersPagesThroughNestedGroups(t *testing.T) {
	page := &trackingPanelPage{CustomPanelPage: NewCustomPanelPage("Audit", "/audit")}
	group := NewPanelNavGroup("Events").Children(
		NewPanelNavGroup("History").Children(page),
	)

	group.RegisterRoutes(wrapper.NewGeneralMux(http.NewServeMux()))
	if !page.registered {
		t.Fatal("expected nested navigation groups to register their descendant pages")
	}
}

func TestPanelNavGroupAcceptsRouteFreeNavigationLinks(t *testing.T) {
	link := NewPanelNavLink("Building 7", "/campuses/2/buildings/7/edit")
	group := NewPanelNavGroup("Buildings").Children(link)
	group.NestUnder("")

	children := group.GetNavigationChildren()
	if len(children) != 1 || children[0] != link {
		t.Fatal("expected the navigation link to remain in the group")
	}
	if got, want := link.GetNavigationDestination(), "/campuses/2/buildings/7/edit"; got != want {
		t.Fatalf("link destination = %q, want %q", got, want)
	}

	mux := &recordingMux{}
	group.RegisterRoutes(mux)
	if len(mux.patterns) != 0 {
		t.Fatalf("navigation link registered %d routes, want none", len(mux.patterns))
	}
}

func TestPanelNavGroupCanNavigateToFirstVisibleChildByNavigationOrder(t *testing.T) {
	later := NewCustomPanelPage("Later", "/later").NavigationOrder(20)
	first := NewCustomPanelPage("First", "/first").NavigationOrder(10)
	group := NewPanelNavGroup("Events").
		NavigateToFirstChild().
		Children(later, first)
	group.NestUnder("")

	navGroup := navigation.NewNavLinkGroup("/admin", group, navTestCtx())
	navGroup.Sort()

	if !navGroup.Link.Navigable {
		t.Fatal("expected the opted-in navigation group to render as a link")
	}
	if got, want := navGroup.Link.URL, "/admin/events/first"; got != want {
		t.Fatalf("group destination = %q, want %q", got, want)
	}
}

func TestPanelNavGroupSkipsLockedFirstChild(t *testing.T) {
	locked := NewCustomPanelPage("Locked", "/locked").
		NavigationOrder(10).
		CanAccess(func(*ctxPanel.PanelPage) bool { return false })
	allowed := NewCustomPanelPage("Allowed", "/allowed").NavigationOrder(20)
	group := NewPanelNavGroup("Events").
		NavigateToFirstChild().
		Children(locked, allowed)
	group.NestUnder("")

	navGroup := navigation.NewNavLinkGroup("/admin", group, navTestCtx())
	navGroup.Sort()

	if got, want := navGroup.Link.URL, "/admin/events/allowed"; got != want {
		t.Fatalf("group destination = %q, want %q", got, want)
	}
}

func TestPanelNavGroupNavigatesThroughFirstOrderedNestedGroup(t *testing.T) {
	direct := NewCustomPanelPage("Direct", "/direct").NavigationOrder(20)
	nestedPage := NewCustomPanelPage("Nested", "/nested")
	nested := NewPanelNavGroup("Earlier").NavigationOrder(10).Children(nestedPage)
	group := NewPanelNavGroup("Events").
		NavigateToFirstChild().
		Children(direct, nested)
	group.NestUnder("")

	navGroup := navigation.NewNavLinkGroup("/admin", group, navTestCtx())
	navGroup.Sort()

	if got, want := navGroup.Link.URL, "/admin/events/earlier/nested"; got != want {
		t.Fatalf("group destination = %q, want %q", got, want)
	}
}
