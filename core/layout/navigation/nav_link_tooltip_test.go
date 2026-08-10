package navigation

import (
	"testing"

	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func TestNewNavLinkIncludesNavigationTooltip(t *testing.T) {
	t.Run("defaults to navigation label", func(t *testing.T) {
		element := IPanel.NewPanelNavElement("Reports", "reports")
		link := NewNavLink("/admin/", element, testNavCtx())
		if link.Tooltip != "Reports" {
			t.Fatalf("expected label as tooltip, got %q", link.Tooltip)
		}
	})

	t.Run("uses explicit tooltip", func(t *testing.T) {
		element := IPanel.NewPanelNavElement("Reports", "reports")
		element.SetNavigationTooltip("Review scheduled reports")
		link := NewNavLink("/admin/", element, testNavCtx())
		if link.Tooltip != "Review scheduled reports" {
			t.Fatalf("expected explicit tooltip, got %q", link.Tooltip)
		}
	})

	t.Run("explicit empty tooltip disables it", func(t *testing.T) {
		element := IPanel.NewPanelNavElement("Reports", "reports")
		element.SetNavigationTooltip("")
		link := NewNavLink("/admin/", element, testNavCtx())
		if link.Tooltip != "" {
			t.Fatalf("expected tooltip to be disabled, got %q", link.Tooltip)
		}
	})
}

func TestNewNavLinkKeepsAKeyButOmitsURLForNavigationOnlyGroups(t *testing.T) {
	element := IPanel.NewPanelNavElement("Settings", "/settings")
	element.Navigable = false

	link := NewNavLink("/admin", element, testNavCtx())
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

func TestNewNavLinkGroupTracksNavigationDepth(t *testing.T) {
	root := IPanel.NewPanelNavElement("Reports", "reports")
	child := IPanel.NewPanelNavElement("Scheduled", "scheduled")
	grandchild := IPanel.NewPanelNavElement("History", "history")
	child.NavigationChildren = []IPanel.IPanelNavElement{grandchild}
	root.NavigationChildren = []IPanel.IPanelNavElement{child}

	group := NewNavLinkGroup("/admin/", root, testNavCtx())
	if group.Link.Depth != 0 {
		t.Fatalf("root depth = %d, want 0", group.Link.Depth)
	}
	if group.SubGroups[0].Link.Depth != 1 {
		t.Fatalf("child depth = %d, want 1", group.SubGroups[0].Link.Depth)
	}
	if group.SubGroups[0].SubGroups[0].Link.Depth != 2 {
		t.Fatalf("grandchild depth = %d, want 2", group.SubGroups[0].SubGroups[0].Link.Depth)
	}
}
