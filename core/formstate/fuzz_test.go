package formstate

import (
	"errors"
	"testing"
)

func fuzzSeedState(t testing.TB) *State {
	t.Helper()
	state := NewWithIdentity(Identity{FormID: "profile", RouteFamily: "/users", Panel: "admin", UserID: "u", SessionID: "s", Operation: "edit", RecordID: "42", FEID: "f"})
	for _, err := range []error{
		state.SetPresent("name", []string{"Alice"}),
		state.SetInvalid("secret", []string{"x"}, errors.New("bad")),
		state.SetNull("optional"),
		state.SetCollection("items", []string{"a", "b"}),
		state.Touch("secret"),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return state
}

// The checkpoint payload is authenticated before decoding, so these inputs
// can only come from our own encoder. The decoder must still reject damaged
// payloads with an error rather than panicking.
func FuzzDecodeCheckpointPayload(f *testing.F) {
	encoded, err := encodeCheckpointPayload(fuzzSeedState(f))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(encoded)
	f.Add([]byte{})
	f.Add([]byte{checkpointPayloadVersion})
	f.Fuzz(func(t *testing.T, data []byte) {
		state, err := decodeCheckpointPayload(data, DefaultLimits())
		if err == nil && state == nil {
			t.Fatal("nil state without error")
		}
	})
}

func FuzzParseCheckpointHeader(f *testing.F) {
	header, err := makeCheckpointHeader("key-a", "edit", "feid", make([]byte, 24))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(append(header, make([]byte, 32)...))
	f.Add([]byte(checkpointMagic))
	f.Fuzz(func(t *testing.T, data []byte) {
		header, ok := parseCheckpointHeader(data)
		if ok && (header.length > len(data) || len(header.nonce) == 0) {
			t.Fatalf("header claims %d bytes of %d", header.length, len(data))
		}
	})
}

// Submission metadata is sent by the browser on every form POST.
func FuzzParseSubmissionMeta(f *testing.F) {
	f.Add([]byte(`{"version":1,"touched":["name"],"commands":[{"type":"add","path":"items","itemId":"a"}]}`))
	f.Add([]byte(`{"version":1,"commands":[{"type":"move","path":"items","itemId":"a","from":0,"to":9}]}`))
	f.Add([]byte(`{"version":1,"commands":[{"type":"reorder","path":"items","order":["a","b"]}]}`))
	f.Add([]byte(`[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[`))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseSubmissionMeta(data, DefaultLimits())
	})
}

func FuzzValidateSubmittedValues(f *testing.F) {
	f.Add("Items[0].Name", "x", "Items[18446744073709551616]", "y")
	f.Add("", "", "a[b[c]]", "\xff")
	f.Fuzz(func(t *testing.T, k1, v1, k2, v2 string) {
		_ = ValidateSubmittedValues(map[string][]string{k1: {v1}, k2: {v2, v1}}, DefaultLimits())
	})
}
