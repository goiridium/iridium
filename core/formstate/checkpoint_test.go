package formstate_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/formstate"
)

func TestCheckpointRoundTripBindsStateAndKeepsSensitiveValuesOutOfTokenText(t *testing.T) {
	now := time.Date(2026, 9, 14, 15, 0, 0, 0, time.UTC)
	codec, err := formstate.NewCodec(formstate.Config{
		Active:        formstate.Key{ID: "key-a", Material: bytes.Repeat([]byte{0x21}, 32)},
		TokenLifetime: time.Hour, DraftLifetime: 4 * time.Hour,
		Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	binding := formstate.Binding{FormID: "profile", RouteFamily: "/users", Panel: "admin", Tenant: "tenant-a", UserID: "user-a", SessionID: "session-a", Operation: "edit", RecordID: "42", FEID: "feid-a", DraftID: "draft-a"}
	state := formstate.NewWithIdentity(bindingToIdentity(binding))
	if err := state.SetPresent("name", []string{"Alice"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetInvalid("secret", []string{"keep-this-input"}, errors.New("not valid")); err != nil {
		t.Fatal(err)
	}
	if err := state.SetNull("optional"); err != nil {
		t.Fatal(err)
	}
	if err := state.SetPresent("empty", []string{}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetCollection("items", []string{"item-a", "item-b"}); err != nil {
		t.Fatal(err)
	}
	if err := state.Touch("secret"); err != nil {
		t.Fatal(err)
	}
	contract := formstate.SubmissionContract{SchemaVersion: formstate.SubmissionContractVersion, ApplicationSchemaVersion: 7, Fields: []formstate.FieldContract{{Path: "name", ControlName: "name", Omission: formstate.OmissionAccept, Codec: "text", CodecVersion: "1", BrowserFingerprint: formstate.BrowserFingerprint([]string{"Alice"}), AcceptedBrowserFingerprint: formstate.BrowserFingerprint([]string{"Alice"}), Parameters: map[string]string{"format": "plain"}}}}
	if err := state.SetSubmissionContract(contract); err != nil {
		t.Fatal(err)
	}
	state.SetBaselineFromCurrent([]string{"item-a", "item-b"})
	token, err := codec.SealAt(state, binding, now)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(token, "Alice") || strings.Contains(token, "keep-this-input") || strings.Contains(token, "name") {
		t.Fatalf("checkpoint leaked plaintext state: %s", token)
	}
	restored, err := codec.OpenAt(token, binding, now.Add(30*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if value, ok := restored.Get("name"); !ok || value.Values()[0] != "Alice" {
		t.Fatalf("round trip lost canonical value: %#v, present=%v", value, ok)
	}
	if value, ok := restored.Get("secret"); !ok || !value.IsInvalid() || value.Raw()[0] != "keep-this-input" || !restored.IsTouched("secret") {
		t.Fatalf("round trip lost invalid/touched state: %#v, present=%v", value, ok)
	}
	if value, ok := restored.Get("optional"); !ok || !value.IsNull() {
		t.Fatalf("round trip lost explicit null state: %#v, present=%v", value, ok)
	}
	if value, ok := restored.Get("empty"); !ok || !value.IsPresent() || len(value.Values()) != 0 {
		t.Fatalf("round trip lost explicit empty state: %#v, present=%v", value, ok)
	}
	collection, ok := restored.Collection("items")
	if !ok || strings.Join(collection.IDs(), ",") != "item-a,item-b" {
		t.Fatalf("round trip lost repeater identity/order: %#v, present=%v", collection, ok)
	}
	if got := restored.Baseline().Order(); strings.Join(got, ",") != "item-a,item-b" {
		t.Fatalf("round trip lost baseline order: %v", got)
	}
	if got := restored.SubmissionContract().Fields[0].Parameters["format"]; got != "plain" {
		t.Fatalf("round trip lost decoding context: %q", got)
	}
	if got := restored.SubmissionContract().ApplicationSchemaVersion; got != 7 {
		t.Fatalf("round trip lost application schema version: %d", got)
	}
	if restored.Metadata().Revision != 1 || restored.Metadata().AbsoluteExpiresAt != now.Add(4*time.Hour).Unix() {
		t.Fatalf("unexpected checkpoint metadata: %#v", restored.Metadata())
	}

	wildcardBinding := binding
	wildcardBinding.Operation = ""
	wildcardBinding.FEID = ""
	if restored, err := codec.OpenAt(token, wildcardBinding, now.Add(30*time.Minute)); err != nil || restored.Identity().Operation != "edit" || restored.Identity().FEID != "feid-a" {
		t.Fatalf("header binding hints did not restore the protected identity: state=%#v err=%v", restored, err)
	}
}

func TestCheckpointRejectsTamperingBindingSubstitutionExpiryAndFutureIssuance(t *testing.T) {
	now := time.Date(2026, 9, 14, 15, 0, 0, 0, time.UTC)
	codec, err := formstate.NewCodec(formstate.DefaultConfig(formstate.Key{ID: "key-a", Material: bytes.Repeat([]byte{0x31}, 32)}))
	if err != nil {
		t.Fatal(err)
	}
	binding := formstate.Binding{FormID: "profile", RouteFamily: "/users", SessionID: "session-a", Operation: "edit", RecordID: "42", FEID: "feid-a", DraftID: "draft-a"}
	state := formstate.NewWithIdentity(bindingToIdentity(binding))
	if err := state.SetPresent("name", []string{"Alice"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        []formstate.FieldContract{{Path: "name", ControlName: "name", Omission: formstate.OmissionAccept, Codec: "text", CodecVersion: "1", BrowserFingerprint: formstate.BrowserFingerprint([]string{"Alice"}), AcceptedBrowserFingerprint: formstate.BrowserFingerprint([]string{"Alice"})}},
	}); err != nil {
		t.Fatal(err)
	}
	token, err := codec.SealAt(state, binding, now)
	if err != nil {
		t.Fatal(err)
	}
	for name, altered := range map[string]string{
		"header":     mutateTokenByte(token, 5),
		"nonce":      mutateTokenByte(token, 8),
		"ciphertext": mutateTokenByte(token, len(token)-2),
	} {
		if _, err := codec.OpenAt(altered, binding, now); err == nil {
			t.Fatalf("tampered %s was accepted", name)
		}
	}
	otherBinding := binding
	otherBinding.SessionID = "session-b"
	if _, err := codec.OpenAt(token, otherBinding, now); err == nil {
		t.Fatal("checkpoint was accepted for another session")
	}
	if _, err := codec.OpenAt(token, binding, now.Add(9*time.Hour)); !errors.Is(err, formstate.ErrExpired) {
		t.Fatalf("expected expiry error, got %v", err)
	}
	if _, err := codec.OpenAt(token, binding, now.Add(-10*time.Minute)); err == nil {
		t.Fatal("a future-issued checkpoint was accepted")
	}
}

func TestCheckpointSupportsTwoReadOnlyRotationKeysAndRejectsOversizedPlaintext(t *testing.T) {
	now := time.Date(2026, 9, 14, 15, 0, 0, 0, time.UTC)
	oldKey := formstate.Key{ID: "old", Material: bytes.Repeat([]byte{0x41}, 32)}
	newKey := formstate.Key{ID: "new", Material: bytes.Repeat([]byte{0x42}, 32)}
	oldCodec, err := formstate.NewCodec(formstate.DefaultConfig(oldKey))
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := formstate.NewCodec(formstate.Config{Active: newKey, Previous: []formstate.Key{oldKey}, TokenLifetime: time.Hour, DraftLifetime: 4 * time.Hour, Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	binding := formstate.Binding{FormID: "profile", RouteFamily: "/users", SessionID: "session-a", Operation: "edit", RecordID: "42"}
	state := formstate.NewWithIdentity(bindingToIdentity(binding))
	if err := state.SetPresent("name", []string{"Alice"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        []formstate.FieldContract{{Path: "name", ControlName: "name", Omission: formstate.OmissionAccept, Codec: "text", CodecVersion: "1", BrowserFingerprint: formstate.BrowserFingerprint([]string{"Alice"}), AcceptedBrowserFingerprint: formstate.BrowserFingerprint([]string{"Alice"})}},
	}); err != nil {
		t.Fatal(err)
	}
	token, err := oldCodec.SealAt(state, binding, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rotated.OpenAt(token, binding, now); err != nil {
		t.Fatalf("rotated codec rejected a retained key: %v", err)
	}
	limits := formstate.DefaultLimits()
	limits.MaxEncodedTokenBytes = 512
	limits.MaxPlaintextBytes = 256
	smallCodec, err := formstate.NewCodec(formstate.Config{Active: newKey, TokenLifetime: time.Hour, DraftLifetime: 4 * time.Hour, Limits: limits, Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	large := formstate.NewWithIdentity(bindingToIdentity(binding))
	if err := large.SetPresent("large", []string{strings.Repeat("x", 400)}); err != nil {
		t.Fatal(err)
	}
	if err := large.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := smallCodec.SealAt(large, binding, now); !errors.Is(err, formstate.ErrTooLarge) {
		t.Fatalf("expected bounded seal failure, got %v", err)
	}
}

// A save asks CheckSize before it stores the record, and seals its answer after.
// The two have to agree, whichever limit a draft is over.
func TestCheckSizeAnswersAsSealDoes(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	binding := formstate.Binding{FormID: "profile", RouteFamily: "/users", SessionID: "session-a", Operation: "edit", RecordID: "42", FEID: "profile-1", DraftID: "draft-1"}
	for name, limits := range map[string]formstate.Limits{
		"MaxPlaintextBytes":    {MaxPlaintextBytes: 1000, MaxEncodedTokenBytes: 4000},
		"MaxEncodedTokenBytes": {MaxPlaintextBytes: 1999, MaxEncodedTokenBytes: 2000},
	} {
		t.Run(name, func(t *testing.T) {
			codec, err := formstate.NewCodec(formstate.Config{
				Active: formstate.Key{ID: "k1", Material: bytes.Repeat([]byte{1}, 32)}, TokenLifetime: time.Hour, DraftLifetime: 4 * time.Hour,
				Limits: limits, Clock: func() time.Time { return now },
			})
			if err != nil {
				t.Fatal(err)
			}
			opened := formstate.NewWithIdentity(bindingToIdentity(binding))
			if err := opened.SetSubmissionContract(formstate.SubmissionContract{SchemaVersion: formstate.SubmissionContractVersion}); err != nil {
				t.Fatal(err)
			}
			token, err := codec.SealAt(opened, binding, now)
			if err != nil {
				t.Fatal(err)
			}
			refused := 0
			for length := range 2000 {
				state, err := codec.OpenAt(token, binding, now)
				if err != nil {
					t.Fatal(err)
				}
				if err := state.SetPresent("text", []string{strings.Repeat("x", length)}); err != nil {
					t.Fatal(err)
				}
				checked := codec.CheckSize(state)
				_, sealed := codec.SealAt(state, binding, now)
				if fmt.Sprint(checked) != fmt.Sprint(sealed) {
					t.Fatalf("a text of %d bytes: CheckSize says %v, Seal %v", length, checked, sealed)
				}
				if errors.Is(checked, formstate.ErrTooLarge) && strings.Contains(checked.Error(), name) {
					refused++
				}
			}
			if refused == 0 || refused == 2000 {
				t.Errorf("%d of 2000 drafts are over %s, want some", refused, name)
			}
		})
	}
}

func bindingToIdentity(binding formstate.Binding) formstate.Identity {
	return formstate.Identity{FormID: binding.FormID, RouteFamily: binding.RouteFamily, Panel: binding.Panel, Tenant: binding.Tenant, UserID: binding.UserID, SessionID: binding.SessionID, Operation: binding.Operation, RecordID: binding.RecordID, FEID: binding.FEID, DraftID: binding.DraftID}
}

func mutateTokenByte(token string, index int) string {
	if index < 0 {
		index = 0
	}
	data := []byte(token)
	if index >= len(data) {
		index = len(data) - 1
	}
	if index < 0 {
		return token
	}
	if data[index] == 'A' {
		data[index] = 'B'
	} else {
		data[index] = 'A'
	}
	return string(data)
}
