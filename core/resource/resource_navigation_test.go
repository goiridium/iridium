package resource

import (
	"testing"

	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func TestNavigationLabelIsUsedByNavigation(t *testing.T) {
	resource := NewResource[struct{}]("BroadcastEvent").NavigationLabel("Broadcast events")
	if resource.GetNavigationLabel() != "Broadcast events" {
		t.Fatalf("expected navigation label, got %q", resource.GetNavigationLabel())
	}
	if resource.GetName() != "BroadcastEvent" {
		t.Fatalf("expected resource name to remain independent, got %q", resource.GetName())
	}
}

func TestNavigationTargetsFirstResourcePage(t *testing.T) {
	resource := NewResource[struct{}]("Jobs").
		Pages(panel.NewCustomPanelPage("List", "/list").NavigationHidden())
	group := navigation.NewNavLinkGroup("/admin", resource)

	if group.Link.URL != "/admin/jobs/list" {
		t.Fatalf("resource navigation URL = %q, want /admin/jobs/list", group.Link.URL)
	}
}
