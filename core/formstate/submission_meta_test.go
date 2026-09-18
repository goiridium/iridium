package formstate_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/formstate"
)

func TestSubmissionMetaRoundTripPreservesIntentAndRejectsDuplicates(t *testing.T) {
	meta := formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Touched: []string{"name", "tags"},
		Commands: []formstate.StructuralCommand{
			{Type: formstate.StructuralCommandAdd, Path: "items"},
			{Type: formstate.StructuralCommandReorder, Path: "items", Order: []string{"item-b", "item-a"}},
		},
	}
	data, err := formstate.EncodeSubmissionMeta(meta, formstate.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := formstate.ParseSubmissionMeta(data, formstate.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded.Touched) != 2 || len(decoded.Commands) != 2 || decoded.Commands[1].Order[0] != "item-b" {
		t.Fatalf("submission metadata round trip lost intent: %#v", decoded)
	}

	for _, malformed := range []string{
		`{"version":1,"version":1,"touched":[],"commands":[]}`,
		`{"version":1,"touched":["name","name"],"commands":[]}`,
		`{"version":1,"touched":[],"commands":[{"type":"remove","path":"items","item_id":"a","unexpected":true}]}`,
	} {
		if _, err := formstate.ParseSubmissionMeta([]byte(malformed), formstate.DefaultLimits()); err == nil {
			t.Fatalf("expected malformed metadata to be rejected: %s", malformed)
		}
	}
}

func TestSubmissionMetaBoundsRejectOversizedValuesAndInvalidCommands(t *testing.T) {
	limits := formstate.DefaultLimits()
	limits.MaxStringBytes = 4
	if _, err := formstate.EncodeSubmissionMeta(formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Touched: []string{"longer"},
	}, limits); err == nil {
		t.Fatal("oversized touched path was accepted")
	}
	if _, err := formstate.EncodeSubmissionMeta(formstate.SubmissionMeta{
		Version:  formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: "items", ItemID: "bad"}},
	}, formstate.DefaultLimits()); err == nil {
		t.Fatal("ambiguous add command was accepted")
	}
	if _, err := formstate.ParseSubmissionMeta([]byte(strings.Repeat("x", formstate.DefaultLimits().MaxSubmissionMetaBytes+1)), formstate.DefaultLimits()); err == nil {
		t.Fatal("oversized metadata was parsed")
	}
	if !errors.Is(formstate.ErrInvalidState, formstate.ErrInvalidState) {
		t.Fatal("sentinel sanity check failed")
	}
}
