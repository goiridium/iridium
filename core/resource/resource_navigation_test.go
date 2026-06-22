package resource

import "testing"

func TestNavigationLabelIsUsedByNavigation(t *testing.T) {
	resource := NewResource[struct{}]("BroadcastEvent").NavigationLabel("Broadcast events")
	if resource.GetName() != "Broadcast events" {
		t.Fatalf("expected navigation label, got %q", resource.GetName())
	}
}
