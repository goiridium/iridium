package panel

import (
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/network/wrapper"
)

type trackingPanelPage struct {
	*CustomPanelPage
	registered bool
}

func (p *trackingPanelPage) RegisterRoutes(wrapper.IMux) {
	p.registered = true
}

func TestPanelNavGroupNestsAndRegistersPagesWithoutItsOwnRoute(t *testing.T) {
	child := &trackingPanelPage{CustomPanelPage: NewCustomPanelPage("Audit Log", "/audit-log")}
	group := NewPanelNavGroup("Settings").Pages(child)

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
	if got, want := group.GetNavigationLabel(), "Configuration"; got != want {
		t.Fatalf("label = %q, want %q", got, want)
	}
	if got, want := group.GetNavigationGroup(), "Administration"; got != want {
		t.Fatalf("navigation group = %q, want %q", got, want)
	}
	if got, want := group.GetNavigationOrder(), 12; got != want {
		t.Fatalf("navigation order = %d, want %d", got, want)
	}
	if !group.HasNavigationTooltip() || group.GetNavigationTooltip() != "Application configuration" {
		t.Fatalf("unexpected tooltip: %q", group.GetNavigationTooltip())
	}
}
