package pages

import (
	"net/http"
	"testing"

	"github.com/goiridium/iridium/network/wrapper"
)

func TestPanelNavLinkNavigationMetadata(t *testing.T) {
	link := NewPanelNavLink("Reports", "reports").
		NavLabel("Live Reports").
		NavTooltip("Daily report dashboard").
		NavGroup("Reporting").
		NavOrder(7)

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
	link := NewPanelNavLink("Reports", "reports").NavHidden()

	if link.ResolveNavElement(navTestCtx()).Visible {
		t.Fatal("expected the hidden link to be suppressed from navigation")
	}
}

func TestPanelNavLinkRegistersNoRoutes(t *testing.T) {
	link := NewPanelNavLink("Reports", "reports")

	link.RegisterRoutes(wrapper.NewGeneralMux(http.NewServeMux()))
}
