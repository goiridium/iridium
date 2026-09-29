package formstate_test

import (
	"fmt"
	"testing"

	"github.com/iridiumgo/iridium/core/formstate"
)

// Collections copied the whole draft (every value) to list the repeaters.
// The form asks for them while building each field's context, so a large
// repeater form did work proportional to fields times values on every
// request. Listing them now copies only the repeaters.
func TestCollectionsDoNotCopyTheDraftValues(t *testing.T) {
	state := formstate.New()
	if err := state.SetCollection("Items", []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	for row := range 500 {
		if err := state.SetPresent(fmt.Sprintf("Items[%d].Code", row), []string{"value"}); err != nil {
			t.Fatal(err)
		}
	}

	allocations := testing.AllocsPerRun(20, func() {
		if collections := state.Collections(); len(collections) != 1 || collections[0].Path != "Items" {
			t.Fatalf("collections = %+v, want Items", collections)
		}
	})
	if allocations > 10 {
		t.Fatalf("listing one repeater allocated %.0f times for a draft of 500 values", allocations)
	}
}
