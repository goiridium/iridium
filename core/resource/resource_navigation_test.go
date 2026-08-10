package resource

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// navTestCtx builds a request-scoped panel page context for nav tests and
// ensures the nav element resolvers are registered.
func navTestCtx() *ctxPanel.PanelPage {
	IPanel.RegisterNavResolvers()
	return ctxPanel.NewPanelPageContext(
		httptest.NewRequest("GET", "/admin", nil),
		httptest.NewRecorder(),
	)
}

func TestNavigationLabelIsUsedByNavigation(t *testing.T) {
	resource := NewResource[struct{}]("BroadcastEvent").NavigationLabel("Broadcast events")
	if got := resource.ResolveNavElement(navTestCtx()).Label; got != "Broadcast events" {
		t.Fatalf("expected navigation label, got %q", got)
	}
	if resource.GetName() != "BroadcastEvent" {
		t.Fatalf("expected resource name to remain independent, got %q", resource.GetName())
	}
}

func TestNavigationTargetsFirstResourcePage(t *testing.T) {
	resource := NewResource[struct{}]("Jobs").
		Pages(panel.NewCustomPanelPage("List", "/list").NavigationHidden())
	group := navigation.NewNavLinkGroup("/admin", resource, navTestCtx())

	if group.Link.URL != "/admin/jobs/list" {
		t.Fatalf("resource navigation URL = %q, want /admin/jobs/list", group.Link.URL)
	}
}

func TestNavigationSkipsLockedFirstResourcePage(t *testing.T) {
	locked := panel.NewCustomPanelPage("Locked", "/locked").
		CanAccess(func(*ctxPanel.PanelPage) bool { return false })
	allowed := panel.NewCustomPanelPage("Allowed", "/allowed")
	resource := NewResource[struct{}]("Jobs").Pages(locked, allowed)

	group := navigation.NewNavLinkGroup("/admin", resource, navTestCtx())
	if got, want := group.Link.URL, "/admin/jobs/allowed"; got != want {
		t.Fatalf("resource destination = %q, want %q", got, want)
	}
}
