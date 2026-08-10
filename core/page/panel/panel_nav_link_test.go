package panel

import (
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func TestPanelNavLinkBuildsPrefixedURLByDefault(t *testing.T) {
	link := NewPanelNavLink("Reports", "reports/live")

	if !link.IsNavigable() {
		t.Fatal("expected the link to render as a navigable nav item")
	}

	navGroup := navigation.NewNavLinkGroup("/admin", link, navTestCtx())
	if got, want := navGroup.Link.URL, "/admin/reports/live"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
	if !navGroup.Link.Navigable {
		t.Fatal("expected the link to remain navigable in the nav bar")
	}
}

func TestPanelNavLinkFullURLUsesDestinationVerbatim(t *testing.T) {
	link := NewPanelNavLink("Docs", "https://example.com/docs").FullURL()

	navGroup := navigation.NewNavLinkGroup("/admin", link, navTestCtx())
	if got, want := navGroup.Link.URL, "https://example.com/docs"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
}

func TestPanelNavLinkFullURLCoversAbsolutePaths(t *testing.T) {
	link := NewPanelNavLink("Audit", "/audit").FullURL()

	navGroup := navigation.NewNavLinkGroup("/admin", link, navTestCtx())
	if got, want := navGroup.Link.URL, "/audit"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
}

func TestPanelNavLinkURLSetterOverridesDestination(t *testing.T) {
	link := NewPanelNavLink("Reports", "reports/live").URL("reports/archive")

	navGroup := navigation.NewNavLinkGroup("/admin", link, navTestCtx())
	if got, want := navGroup.Link.URL, "/admin/reports/archive"; got != want {
		t.Fatalf("link URL = %q, want %q", got, want)
	}
}

func TestPanelNavLinkNavigationMetadata(t *testing.T) {
	link := NewPanelNavLink("Reports", "reports").
		NavigationLabel("Live Reports").
		NavigationTooltip("Daily report dashboard").
		NavigationGroup("Reporting").
		NavigationOrder(7)

	concrete := link.ResolveNavElement(navTestCtx())
	if got, want := concrete.Label, "Live Reports"; got != want {
		t.Fatalf("label = %q, want %q", got, want)
	}
	if got, want := concrete.Group, "Reporting"; got != want {
		t.Fatalf("navigation group = %q, want %q", got, want)
	}
	if got, want := concrete.Order, 7; got != want {
		t.Fatalf("navigation order = %d, want %d", got, want)
	}
	if !concrete.HasTooltip || concrete.Tooltip != "Daily report dashboard" {
		t.Fatalf("unexpected tooltip: %q", concrete.Tooltip)
	}
}

func TestPanelNavLinkNavigationHiddenSuppressesIt(t *testing.T) {
	link := NewPanelNavLink("Reports", "reports").NavigationHidden()

	if link.ResolveNavElement(navTestCtx()).Visible {
		t.Fatal("expected the hidden link to be suppressed from navigation")
	}
}

func TestPanelNavLinkRegistersNoRoutes(t *testing.T) {
	link := NewPanelNavLink("Reports", "reports")

	link.RegisterRoutes(wrapper.NewGeneralMux(http.NewServeMux()))
}
