package formstate

import (
	"bytes"
	"errors"
	"testing"
)

func TestCheckpointPayloadEncodingIsDeterministic(t *testing.T) {
	first := NewWithIdentity(Identity{FormID: "profile", RouteFamily: "/users", SessionID: "session-a", DraftID: "draft-a"})
	second := NewWithIdentity(first.identity)
	for _, state := range []*State{first, second} {
		state.metadata = CheckpointMetadata{Revision: 2, IssuedAt: 10, ExpiresAt: 20, AbsoluteExpiresAt: 30}
		state.advisory = Advisory{ObservedAt: 5, InstanceID: "instance-a"}
		if err := state.SetSubmissionContract(SubmissionContract{
			SchemaVersion: SubmissionContractVersion,
			Fields: []FieldContract{{
				Path: "name", ControlName: "name", Omission: OmissionAccept,
				Codec: "text", CodecVersion: "1",
				BrowserFingerprint:         BrowserFingerprint([]string{"Alice"}),
				AcceptedBrowserFingerprint: BrowserFingerprint([]string{"Alice"}),
				Parameters:                 map[string]string{"z": "last", "a": "first"},
			}},
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := first.SetPresent("name", []string{"Alice"}); err != nil {
		t.Fatal(err)
	}
	if err := first.SetPresent("city", []string{"Toronto"}); err != nil {
		t.Fatal(err)
	}
	if err := first.SetCollection("items", []string{"item-a", "item-b"}); err != nil {
		t.Fatal(err)
	}
	if err := first.Touch("city"); err != nil {
		t.Fatal(err)
	}
	first.SetBaselineFromCurrent([]string{"item-a", "item-b"})

	if err := second.SetPresent("city", []string{"Toronto"}); err != nil {
		t.Fatal(err)
	}
	if err := second.SetPresent("name", []string{"Alice"}); err != nil {
		t.Fatal(err)
	}
	if err := second.SetCollection("items", []string{"item-a", "item-b"}); err != nil {
		t.Fatal(err)
	}
	if err := second.Touch("city"); err != nil {
		t.Fatal(err)
	}
	second.SetBaselineFromCurrent([]string{"item-a", "item-b"})

	firstPayload, err := encodeCheckpointPayload(first)
	if err != nil {
		t.Fatal(err)
	}
	secondPayload, err := encodeCheckpointPayload(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstPayload, secondPayload) {
		t.Fatal("equivalent states produced different checkpoint payloads")
	}
}

func TestCheckpointPayloadRejectsTrailingAndLegacyData(t *testing.T) {
	state := NewWithIdentity(Identity{FormID: "profile", RouteFamily: "/users", SessionID: "session-a", DraftID: "draft-a"})
	if err := state.SetSubmissionContract(SubmissionContract{SchemaVersion: SubmissionContractVersion}); err != nil {
		t.Fatal(err)
	}
	payload, err := encodeCheckpointPayload(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeCheckpointPayload(append(append([]byte(nil), payload...), 0), DefaultLimits()); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("trailing payload data was accepted: %v", err)
	}
	if _, err := decodeCheckpointPayload([]byte(`{"version":1}`), DefaultLimits()); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("legacy JSON payload was accepted: %v", err)
	}
}
