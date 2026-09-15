package traits

import (
	"testing"

	"github.com/iridiumgo/iridium/network/wrapper"
)

func TestPrefixedSubActionableDoesNotRewriteCarrierRoutes(t *testing.T) {
	carrier := NewActionable()
	carrier.Register("child/", func(string, wrapper.IMux) {})

	parent := NewActionable()
	parent.PrefixedSubActionable("/first/", carrier)
	parent.PrefixedSubActionable("/second/", carrier)

	if got := carrier.actions[0].routeSegments; len(got) != 1 || got[0] != "child/" {
		t.Fatalf("carrier route was mutated: %v", got)
	}

	if got := parent.actions[0].routeSegments; len(got) != 2 || got[0] != "/first/" || got[1] != "child/" {
		t.Fatalf("unexpected first composed route: %v", got)
	}
	if got := parent.actions[1].routeSegments; len(got) != 2 || got[0] != "/second/" || got[1] != "child/" {
		t.Fatalf("unexpected second composed route: %v", got)
	}
}

func TestExecuteDoesNotNormaliseStoredRoutes(t *testing.T) {
	actionable := NewActionable()
	actionable.Register("child/", func(route string, _ wrapper.IMux) {
		if route != "/child" {
			t.Errorf("expected normalised route /child, got %q", route)
		}
	})

	actionable.Execute(nil)

	if got := actionable.actions[0].routeSegments[0]; got != "child/" {
		t.Fatalf("Execute mutated the stored route to %q", got)
	}
}
