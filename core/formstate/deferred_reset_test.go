package formstate_test

import (
	"slices"
	"testing"

	"github.com/goiridium/iridium/core/formstate"
)

// A deferred reset leaves the value readable until it is applied, and a write
// to the path in between cancels it.
func TestADeferredResetWaitsAndAWriteCancelsIt(t *testing.T) {
	state := formstate.New()
	for _, path := range []string{"kept", "set", "reset", "initialized", "dropped"} {
		if err := state.SetPresent(path, []string{"user"}); err != nil {
			t.Fatal(err)
		}
		if err := state.DeferReset(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := state.DeferReset("absent"); err != nil {
		t.Fatal(err)
	}
	if value, ok := state.Get("kept"); !ok || !slices.Equal(value.Values(), []string{"user"}) {
		t.Fatalf("a deferred reset must leave the value readable, got %v %v", value.Values(), ok)
	}
	if err := state.SetPresent("set", []string{"action"}); err != nil {
		t.Fatal(err)
	}
	if err := state.Reset("reset"); err != nil {
		t.Fatal(err)
	}
	if initialized, err := state.Initialize("initialized", formstate.Present("default")); err != nil || !initialized {
		t.Fatalf("a value due to be reset must take an initial value, initialized=%v err=%v", initialized, err)
	}

	if reset := state.Clone().ApplyDeferredResets(); !slices.Equal(reset, []string{"dropped", "kept"}) {
		t.Fatalf("a clone must carry the deferred resets, got %v", reset)
	}
	if _, ok := state.Get("kept"); !ok {
		t.Fatal("resetting a clone must leave the original alone")
	}

	generation := state.Generation()
	if reset := state.ApplyDeferredResets(); !slices.Equal(reset, []string{"dropped", "kept"}) {
		t.Fatalf("expected the values nothing wrote to be reset, got %v", reset)
	}
	if state.Generation() == generation {
		t.Fatal("applying a reset must change the generation")
	}
	for path, want := range map[string][]string{"set": {"action"}, "initialized": {"default"}} {
		if value, ok := state.Get(path); !ok || !slices.Equal(value.Values(), want) {
			t.Fatalf("%s: want %v, got %v %v", path, want, value.Values(), ok)
		}
	}
	for _, path := range []string{"kept", "reset", "dropped", "absent"} {
		if _, ok := state.Get(path); ok {
			t.Fatalf("%s must have no value", path)
		}
	}
	if reset := state.ApplyDeferredResets(); reset != nil {
		t.Fatalf("resets apply once, got %v", reset)
	}
}

// Replacing the draft keeps a deferred reset only for a value passed through
// unchanged.
func TestReplaceKeepsTheDeferredResetOfAnUnchangedValue(t *testing.T) {
	state := formstate.New()
	for _, path := range []string{"same", "changed", "removed"} {
		if err := state.SetPresent(path, []string{"user"}); err != nil {
			t.Fatal(err)
		}
		if err := state.DeferReset(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := state.Replace(map[string]formstate.Value{
		"same":    formstate.Present("user"),
		"changed": formstate.Present("action"),
	}); err != nil {
		t.Fatal(err)
	}
	if reset := state.ApplyDeferredResets(); !slices.Equal(reset, []string{"same"}) {
		t.Fatalf("expected only the unchanged value to be reset, got %v", reset)
	}
	if value, ok := state.Get("changed"); !ok || !slices.Equal(value.Values(), []string{"action"}) {
		t.Fatalf("a replaced value must be kept, got %v %v", value.Values(), ok)
	}
}

// Moving a repeater's rows applies its deferred resets first: they name their
// values by row index.
func TestMovingRowsAppliesDeferredResets(t *testing.T) {
	first, err := formstate.NewItemID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := formstate.NewItemID()
	if err != nil {
		t.Fatal(err)
	}
	state := formstate.New()
	if err := state.SetCollection("Items", []string{first, second}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetPresent("Items[1].Note", []string{"user"}); err != nil {
		t.Fatal(err)
	}
	if err := state.DeferReset("Items[1].Note"); err != nil {
		t.Fatal(err)
	}
	if err := state.RemoveCollectionItem("Items", first); err != nil {
		t.Fatal(err)
	}
	if value, ok := state.Get("Items[0].Note"); ok {
		t.Fatalf("the moved row's value was due to be reset, got %v", value.Values())
	}
	if reset := state.ApplyDeferredResets(); reset != nil {
		t.Fatalf("the reset was applied when the row moved, got %v", reset)
	}
}
