package formstate_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/formstate"
)

// Input over the limit couldn't be sealed, so the response to it failed. A
// checkpoint keeps the value before it, wherever its row has moved, while the
// draft itself still holds the input.
func TestACheckpointKeepsTheValueBeforeInputTooLongForIt(t *testing.T) {
	now := time.Date(2026, 9, 14, 15, 0, 0, 0, time.UTC)
	codec, err := formstate.NewCodec(formstate.Config{
		Active:        formstate.Key{ID: "key-a", Material: bytes.Repeat([]byte{0x21}, 32)},
		TokenLifetime: time.Hour, DraftLifetime: 4 * time.Hour,
		Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	binding := formstate.Binding{FormID: "article", RouteFamily: "/articles", SessionID: "session-a", Operation: "edit", RecordID: "42", DraftID: "draft-a"}
	state := formstate.NewWithIdentity(bindingToIdentity(binding))
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(state.SetPresent("Lines[0].Text", []string{"first"}))
	check(state.SetPresent("Lines[1].Text", []string{"second"}))
	check(state.SetCollection("Lines", []string{"item-a", "item-b"}))
	check(state.SetSubmissionContract(formstate.SubmissionContract{SchemaVersion: formstate.SubmissionContractVersion}))
	state.SetBaselineFromCurrent(nil)

	long := strings.Repeat("a", 64<<10+1)
	check(state.SetTooLong("Lines[1].Text", []string{long}))
	check(state.SetTooLong("New", []string{long}))
	check(state.RemoveCollectionItem("Lines", "item-a"))

	token, err := codec.SealAt(state, binding, now)
	if err != nil {
		t.Fatalf("sealing a draft with long input: %v", err)
	}
	if got := state.TooLong("Lines[0].Text"); got != len(long) || !state.IsDirty() {
		t.Errorf("after sealing, the draft holds %d bytes of the input and has changes: %v; want %d and true", got, state.IsDirty(), len(long))
	}
	restored, err := codec.OpenAt(token, binding, now)
	if err != nil {
		t.Fatal(err)
	}
	if value, _ := restored.Get("Lines[0].Text"); !value.IsPresent() || value.Values()[0] != "second" || restored.TooLong("Lines[0].Text") != 0 {
		t.Errorf("the checkpoint holds %q for the row's text, want the one before the input", value.Values())
	}
	if _, held := restored.Get("New"); held {
		t.Error("the checkpoint holds a value for a field that had none")
	}
}
