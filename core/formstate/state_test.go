package formstate_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/formstate"
)

func TestStateKeepsMissingEmptyNullAndInvalidDistinct(t *testing.T) {
	state := formstate.New()
	if _, ok := state.Get("name"); ok {
		t.Fatal("a new field must be absent")
	}
	if err := state.Clear("name"); err != nil {
		t.Fatal(err)
	}
	if value, ok := state.Get("name"); !ok || !value.IsPresent() || len(value.Values()) != 0 {
		t.Fatalf("expected an explicit empty value, got %#v, present=%v", value, ok)
	}
	if err := state.SetNull("nullable"); err != nil {
		t.Fatal(err)
	}
	if value, ok := state.Get("nullable"); !ok || !value.IsNull() {
		t.Fatalf("expected explicit null, got %#v, present=%v", value, ok)
	}
	if err := state.SetInvalid("age", []string{"not-a-number"}, nil); err != nil {
		t.Fatal(err)
	}
	value, ok := state.Get("age")
	if !ok || !value.IsInvalid() || len(value.Raw()) != 1 || value.Raw()[0] != "not-a-number" {
		t.Fatalf("expected invalid raw input to survive, got %#v, present=%v", value, ok)
	}
	if _, ok := state.Get("missing"); ok {
		t.Fatal("an unrelated missing entry must remain absent")
	}
}

func TestStateViewsAndReplacementCannotMutateLifecycleStorage(t *testing.T) {
	identity := formstate.Identity{FormID: "profile", RouteFamily: "/users", Operation: "edit", SessionID: "session-a", RecordID: "42", FEID: "form-a", DraftID: "draft-a"}
	state := formstate.NewWithIdentity(identity)
	if err := state.SetPresent("name", []string{"Alice"}); err != nil {
		t.Fatal(err)
	}
	if err := state.Touch("name"); err != nil {
		t.Fatal(err)
	}
	state.SetBaselineFromCurrent(nil)
	initialGeneration := state.Generation()

	view := state.View()
	values := view.Values()
	values["name"] = formstate.Present("changed through copied map")
	name, _ := state.Get("name")
	if name.Values()[0] != "Alice" {
		t.Fatalf("view map exposed mutable state: %#v", name.Values())
	}
	if view.Identity() != identity {
		t.Fatalf("view changed identity: %#v", view.Identity())
	}
	if !view.Touched("name") || view.Dirty() {
		t.Fatalf("expected a clean touched baseline, touched=%v dirty=%v", view.Touched("name"), view.Dirty())
	}

	if err := state.Replace(map[string]formstate.Value{"name": formstate.Present("Bob")}); err != nil {
		t.Fatal(err)
	}
	if state.Identity() != identity {
		t.Fatalf("Replace changed protected identity: %#v", state.Identity())
	}
	if !state.IsTouched("name") || !state.IsDirty() || state.Generation() <= initialGeneration {
		t.Fatalf("replacement did not invalidate the draft correctly: touched=%v dirty=%v generation=%d", state.IsTouched("name"), state.IsDirty(), state.Generation())
	}
	if err := state.Reset("name"); err != nil {
		t.Fatal(err)
	}
	if _, ok := state.Get("name"); ok {
		t.Fatal("Reset must remove initialization")
	}
	if state.Identity() != identity {
		t.Fatalf("Reset changed protected identity: %#v", state.Identity())
	}
}

func TestStateBaselineDistinguishesOrderAndInvalidInput(t *testing.T) {
	first := map[string]formstate.Value{
		"items[one].name": formstate.Present("A"),
		"items[two].name": formstate.Present("B"),
	}
	second := formstate.ComputeBaseline(first, []string{"one", "two"})
	if second.RootDigest() == "" || len(second.FieldDigests()) != 2 {
		t.Fatalf("expected a complete baseline, got %#v", second)
	}
	if second.RootDigest() == formstate.ComputeBaseline(first, []string{"two", "one"}).RootDigest() {
		t.Fatal("repeater order must affect the root digest")
	}
	invalid := map[string]formstate.Value{
		"items[one].name": formstate.InvalidMessage([]string{"A"}, "bad value"),
		"items[two].name": formstate.Present("B"),
	}
	if second.RootDigest() == formstate.ComputeBaseline(invalid, []string{"one", "two"}).RootDigest() {
		t.Fatal("invalid draft input must not hash as its previous valid value")
	}
}

func TestStateInitializationJoinsAnExistingCleanBaseline(t *testing.T) {
	state := formstate.New()
	if err := state.SetPresent("name", []string{"Alice"}); err != nil {
		t.Fatal(err)
	}
	state.SetBaselineFromCurrent(nil)

	initialized, err := state.Initialize("new-field", formstate.Present("default"))
	if err != nil || !initialized {
		t.Fatalf("expected default initialization, initialized=%v err=%v", initialized, err)
	}
	if state.IsDirty() {
		t.Fatal("a newly materialized default must join the existing clean baseline")
	}
	if initialized, err := state.Initialize("new-field", formstate.Present("ignored")); err != nil || initialized {
		t.Fatalf("existing state must not be replaced, initialized=%v err=%v", initialized, err)
	}
	if err := state.SetPresent("new-field", []string{"edited"}); err != nil {
		t.Fatal(err)
	}
	if !state.IsDirty() {
		t.Fatal("editing an initialized default must mark the draft dirty")
	}
}

func TestCollectionInitializationJoinsAnExistingCleanBaseline(t *testing.T) {
	state := formstate.New()
	state.SetBaselineFromCurrent(nil)
	initialized, err := state.InitializeCollection("Items", []string{"item-a"})
	if err != nil || !initialized {
		t.Fatalf("expected collection initialization, initialized=%v err=%v", initialized, err)
	}
	if state.IsDirty() {
		t.Fatal("a newly materialized collection must join the existing clean baseline")
	}
	if initialized, err := state.InitializeCollection("Items", []string{"item-b"}); err != nil || initialized {
		t.Fatalf("existing collection must not be replaced, initialized=%v err=%v", initialized, err)
	}
}

// An order can be that of a page which doesn't show the last change to the rows
// yet. It moves the rows it names among the places they hold; the others stay
// where they are.
func TestReorderCollectionMovesTheRowsItNames(t *testing.T) {
	for name, test := range map[string]struct{ rows, order, want []string }{
		"every row":            {[]string{"a", "b", "c"}, []string{"c", "a", "b"}, []string{"c", "a", "b"}},
		"a row added since":    {[]string{"a", "b", "c", "new"}, []string{"b", "a", "c"}, []string{"b", "a", "c", "new"}},
		"a row copied since":   {[]string{"a", "copy", "b", "c"}, []string{"c", "b", "a"}, []string{"c", "copy", "b", "a"}},
		"a row removed since":  {[]string{"b", "c"}, []string{"a", "c", "b"}, []string{"c", "b"}},
		"only rows gone since": {[]string{"a", "b"}, []string{"d", "c"}, []string{"a", "b"}},
	} {
		t.Run(name, func(t *testing.T) {
			state := formstate.New()
			for index, row := range test.rows {
				if err := state.SetPresent(fmt.Sprintf("Items[%d].Name", index), []string{row}); err != nil {
					t.Fatal(err)
				}
			}
			if err := state.SetCollection("Items", test.rows); err != nil {
				t.Fatal(err)
			}
			if err := state.ReorderCollection("Items", test.order); err != nil {
				t.Fatal(err)
			}
			collection, _ := state.Collection("Items")
			names := make([]string, len(test.rows))
			for index := range names {
				value, _ := state.Get(fmt.Sprintf("Items[%d].Name", index))
				names[index] = strings.Join(value.Values(), "")
			}
			if !slices.Equal(collection.IDs(), test.want) || !slices.Equal(names, test.want) {
				t.Errorf("the rows are %v with the values %v, want %v", collection.IDs(), names, test.want)
			}
		})
	}
	state := formstate.New()
	if err := state.SetCollection("Items", []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if err := state.ReorderCollection("Items", []string{"a", "a"}); err == nil {
		t.Error("an order naming a row twice was accepted")
	}
}

func TestCollectionCommandsKeepStableIdentityAndTouchedValuesAligned(t *testing.T) {
	state := formstate.New()
	if err := state.SetPresent("Items[0].Name", []string{"first"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetPresent("Items[1].Name", []string{"second"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetCollection("Items", []string{"item-a", "item-b"}); err != nil {
		t.Fatal(err)
	}
	if err := state.Touch("Items[1].Name"); err != nil {
		t.Fatal(err)
	}
	if err := state.ReorderCollection("Items", []string{"item-b", "item-a"}); err != nil {
		t.Fatal(err)
	}
	if value, _ := state.Get("Items[0].Name"); value.Values()[0] != "second" || !state.IsTouched("Items[0].Name") {
		t.Fatalf("reorder did not keep item identity with its value: %#v touched=%v", value, state.IsTouched("Items[0].Name"))
	}
	if state.IsTouched("Items[1].Name") {
		t.Fatal("reorder left touched state on the old numeric slot")
	}

	newID, err := state.DuplicateCollectionItem("Items", "item-b")
	if err != nil {
		t.Fatal(err)
	}
	if newID == "item-a" || newID == "item-b" {
		t.Fatalf("duplicate reused an existing item ID: %q", newID)
	}
	if value, _ := state.Get("Items[1].Name"); value.Values()[0] != "second" {
		t.Fatalf("duplicate did not copy the source item: %#v", value)
	}
	if err := state.RemoveCollectionItem("Items", "item-b"); err != nil {
		t.Fatal(err)
	}
	collection, ok := state.Collection("Items")
	if !ok || len(collection.IDs()) != 2 || collection.IDs()[1] != "item-a" {
		t.Fatalf("remove produced an invalid collection: %#v, present=%v", collection, ok)
	}
}

func TestCollectionPathsFollowItemIdentityAfterRemoval(t *testing.T) {
	state := formstate.New()
	if err := state.SetCollection("Items", []string{"item-a", "item-b", "item-c"}); err != nil {
		t.Fatal(err)
	}
	previous := state.Collections()
	if err := state.RemoveCollectionItem("Items", "item-a"); err != nil {
		t.Fatal(err)
	}
	paths := state.RebaseCollectionPaths([]string{
		"Items[1].Name", "Items[0].Name", "Items[2].Name", "OtherItems[1].Name", "Items",
	}, previous)
	want := []string{"Items[0].Name", "Items[1].Name", "OtherItems[1].Name", "Items"}
	if !slices.Equal(paths, want) {
		t.Fatalf("paths after removing first item = %v, want %v", paths, want)
	}
}

func TestBaselineCollectionDigestIsUnambiguous(t *testing.T) {
	ambiguous := formstate.New()
	if err := ambiguous.SetCollection("A", []string{"collection", "B"}); err != nil {
		t.Fatal(err)
	}
	ambiguous.SetBaselineFromCurrent(nil)

	split := formstate.New()
	if err := split.SetCollection("A", []string{}); err != nil {
		t.Fatal(err)
	}
	if err := split.SetCollection("B", []string{}); err != nil {
		t.Fatal(err)
	}
	split.SetBaselineFromCurrent(nil)

	if ambiguous.View().Baseline().RootDigest() == split.View().Baseline().RootDigest() {
		t.Fatal("collection item IDs must not be ambiguous with adjacent collection sections")
	}
}

// Set and Touch create the value map of a zero State; Initialize wrote into
// it unguarded and panicked.
func TestInitializeOnAZeroState(t *testing.T) {
	var state formstate.State
	stored, err := state.Initialize("Name", formstate.Present("draft"))
	if err != nil || !stored {
		t.Fatalf("Initialize on a zero state: stored %v, err %v", stored, err)
	}
	if value, ok := state.Get("Name"); !ok || len(value.Values()) != 1 || value.Values()[0] != "draft" {
		t.Fatalf("Get after Initialize: %v %v", value, ok)
	}
}
