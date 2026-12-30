package formstate_test

import (
	"bytes"
	"errors"
	"slices"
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

// A value the draft was given by the server, a record's text or what a callback
// wrote, has no limit of its own: the draft's size as a whole is what a
// checkpoint is held to, and going over it names the limit.
func TestACheckpointHoldsALongerValueThanABrowserMaySend(t *testing.T) {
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
	draft := func(text string) *formstate.State {
		state := formstate.NewWithIdentity(bindingToIdentity(binding))
		if err := errors.Join(
			state.SetPresent("Notes", []string{text}),
			state.SetInvalid("Published", []string{text}, errors.New("not a date")),
			state.SetSubmissionContract(formstate.SubmissionContract{SchemaVersion: formstate.SubmissionContractVersion}),
		); err != nil {
			t.Fatal(err)
		}
		return state
	}

	long := strings.Repeat("a", 100_000)
	token, err := codec.SealAt(draft(long), binding, now)
	if err != nil {
		t.Fatalf("sealing a draft with a text of 100,000 bytes: %v", err)
	}
	restored, err := codec.OpenAt(token, binding, now)
	if err != nil {
		t.Fatalf("opening a draft with a text of 100,000 bytes: %v", err)
	}
	if notes, _ := restored.Get("Notes"); !slices.Equal(notes.Values(), []string{long}) {
		t.Errorf("the checkpoint holds %d values for the text, want the text", len(notes.Values()))
	}
	if published, _ := restored.Get("Published"); !published.IsInvalid() || !slices.Equal(published.Raw(), []string{long}) {
		t.Errorf("the checkpoint holds %d values for the unreadable date, want what was stored", len(published.Raw()))
	}

	_, err = codec.SealAt(draft(strings.Repeat("a", 400_000)), binding, now)
	var failure *formstate.Failure
	if !errors.As(err, &failure) || failure.Kind() != formstate.FailureTooLarge {
		t.Fatalf("sealing a draft over the limit on its size: %v, want it refused as too large", err)
	}
	if !strings.Contains(err.Error(), "FormStateLimits.MaxPlaintextBytes") || !strings.Contains(err.Error(), "786432") {
		t.Errorf("the refusal reads %q, want it to name the limit", err)
	}
}
