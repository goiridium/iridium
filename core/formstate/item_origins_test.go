package formstate

import "testing"

// Item origins are sealed beside the item IDs (payload version 2), and only
// for items still in a collection. A checkpoint sealed before (version 1,
// each record row's origin inside its ID) still opens with its rows' origins.
func TestCheckpointPayloadKeepsItemOrigins(t *testing.T) {
	legacy, err := NewRecordItemID(2, "ab12")
	if err != nil {
		t.Fatal(err)
	}
	loaded, _ := NewItemID()
	added, _ := NewItemID()
	state := NewWithIdentity(Identity{FormID: "rows", RouteFamily: "/rows", SessionID: "session-a", DraftID: "draft-a"})
	if err := state.SetSubmissionContract(SubmissionContract{SchemaVersion: SubmissionContractVersion}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetCollection("Comments", []string{legacy, loaded, added}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetItemOrigin(loaded, RecordOrigin{Index: 0, KeyFingerprint: "cd34"}); err != nil {
		t.Fatal(err)
	}
	open := func(payload []byte, err error) *State {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := decodeCheckpointPayload(payload, DefaultLimits())
		if err != nil {
			t.Fatalf("decoding: %v", err)
		}
		return decoded
	}
	expect := func(t *testing.T, state *State, itemID string, want RecordOrigin, wantOK bool) {
		t.Helper()
		if got, ok := state.ItemOrigin(itemID); ok != wantOK || got != want {
			t.Errorf("origin of %s = %+v, %v; want %+v, %v", itemID, got, ok, want, wantOK)
		}
	}

	decoded := open(encodeCheckpointPayload(state))
	expect(t, decoded, loaded, RecordOrigin{Index: 0, KeyFingerprint: "cd34"}, true)
	expect(t, decoded, legacy, RecordOrigin{Index: 2, KeyFingerprint: "ab12"}, true)
	expect(t, decoded, added, RecordOrigin{}, false)

	legacyOnly := open(encodeCheckpointPayloadVersion(state, 1))
	expect(t, legacyOnly, legacy, RecordOrigin{Index: 2, KeyFingerprint: "ab12"}, true)
	expect(t, legacyOnly, added, RecordOrigin{}, false)

	// A stored origin wins over the one a legacy ID holds.
	if err := state.SetItemOrigin(legacy, RecordOrigin{Index: 1, KeyFingerprint: "ab12"}); err != nil {
		t.Fatal(err)
	}
	if err := state.RemoveCollectionItem("Comments", loaded); err != nil {
		t.Fatal(err)
	}
	decoded = open(encodeCheckpointPayload(state))
	expect(t, decoded, legacy, RecordOrigin{Index: 1, KeyFingerprint: "ab12"}, true)
	expect(t, decoded, loaded, RecordOrigin{}, false)
	if len(decoded.origins) != 1 {
		t.Errorf("sealed origins %v, want only the legacy row's", decoded.origins)
	}
}
