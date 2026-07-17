package navigation

import (
	"testing"

	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func TestNewNavLinkIncludesNavigationTooltip(t *testing.T) {
	t.Run("defaults to navigation label", func(t *testing.T) {
		element := IPanel.NewPanelNavElement("Reports", "reports")
		link := NewNavLink("/admin/", element)
		if link.Tooltip != "Reports" {
			t.Fatalf("expected label as tooltip, got %q", link.Tooltip)
		}
	})

	t.Run("uses explicit tooltip", func(t *testing.T) {
		element := IPanel.NewPanelNavElement("Reports", "reports")
		element.SetNavigationTooltip("Review scheduled reports")
		link := NewNavLink("/admin/", element)
		if link.Tooltip != "Review scheduled reports" {
			t.Fatalf("expected explicit tooltip, got %q", link.Tooltip)
		}
	})

	t.Run("explicit empty tooltip disables it", func(t *testing.T) {
		element := IPanel.NewPanelNavElement("Reports", "reports")
		element.SetNavigationTooltip("")
		link := NewNavLink("/admin/", element)
		if link.Tooltip != "" {
			t.Fatalf("expected tooltip to be disabled, got %q", link.Tooltip)
		}
	})
}

func TestNewNavLinkKeepsAKeyButOmitsURLForNavigationOnlyGroups(t *testing.T) {
	element := IPanel.NewPanelNavElement("Settings", "/settings")
	element.Navigable = false

	link := NewNavLink("/admin", element)
	if link.Key != "/admin/settings" {
		t.Fatalf("key = %q, want %q", link.Key, "/admin/settings")
	}
	if link.URL != "" {
		t.Fatalf("URL = %q, want no navigable URL", link.URL)
	}
	if link.Navigable {
		t.Fatal("expected navigation-only group link")
	}
}
