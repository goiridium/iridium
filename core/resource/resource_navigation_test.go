package resource_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/resource"
)

func TestNavigationLabelIsUsedByNavigation(t *testing.T) {
	r := resource.NewResource[struct{}]("BroadcastEvent").NavigationLabel("Broadcast events")
	if r.GetNavigationLabel() != "Broadcast events" {
		t.Fatalf("expected navigation label, got %q", r.GetNavigationLabel())
	}
	if r.GetName() != "BroadcastEvent" {
		t.Fatalf("expected resource name to remain independent, got %q", r.GetName())
	}
}

func TestNavigationTargetsFirstResourcePage(t *testing.T) {
	r := resource.NewResource[struct{}]("Jobs").
		Pages(panel.NewCustomPanelPage("List", "/list").NavigationHidden())
	group := navigation.NewNavLinkGroup("/admin", r)

	if group.Link.URL != "/admin/jobs/list" {
		t.Fatalf("resource navigation URL = %q, want /admin/jobs/list", group.Link.URL)
	}
}
