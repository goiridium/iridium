package navigation

import (
	"testing"

	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func TestNewNavLinkIncludesNavigationTooltip(t *testing.T) {
	element := IPanel.NewPanelNavElement("Reports", "reports")
	element.SetNavigationTooltip("Review scheduled reports")

	link := NewNavLink("/admin/", element)
	if link.Tooltip != "Review scheduled reports" {
		t.Fatalf("expected navigation tooltip to be copied, got %q", link.Tooltip)
	}
}
