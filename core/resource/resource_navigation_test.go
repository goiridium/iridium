package resource

import "testing"

func TestNavigationLabelIsUsedByNavigation(t *testing.T) {
	resource := NewResource[struct{}]("BroadcastEvent").NavigationLabel("Broadcast events")
	if resource.GetNavigationLabel() != "Broadcast events" {
		t.Fatalf("expected navigation label, got %q", resource.GetNavigationLabel())
	}
	if resource.GetName() != "BroadcastEvent" {
		t.Fatalf("expected resource name to remain independent, got %q", resource.GetName())
	}
}
