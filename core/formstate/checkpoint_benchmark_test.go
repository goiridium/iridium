package formstate_test

import (
	"bytes"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/core/formstate"
)

func representativeCheckpointFixture() (*formstate.State, *formstate.Codec, formstate.Binding, formstate.SubmissionMeta) {
	binding := formstate.Binding{
		FormID: "city", RouteFamily: "/test/city", Panel: "admin", Tenant: "tenant-a",
		UserID: "user-a", SessionID: "session-a", Operation: "edit", RecordID: "42",
		FEID: "city-form", DraftID: "draft-a",
	}
	state := formstate.NewWithIdentity(formstate.Identity{
		FormID: binding.FormID, RouteFamily: binding.RouteFamily, Panel: binding.Panel,
		Tenant: binding.Tenant, UserID: binding.UserID, SessionID: binding.SessionID,
		Operation: binding.Operation, RecordID: binding.RecordID, FEID: binding.FEID,
		DraftID: binding.DraftID,
	})
	values := map[string][]string{
		"Name":       {"Toronto"},
		"Population": {"2930000"},
		"Region":     {"ON"},
		"Tags":       {"large", "capital", "lake"},
		"Enabled":    {"true"},
		"StartTime":  {"2026-09-16T09:30"},
	}
	fields := make([]formstate.FieldContract, 0, len(values))
	for path, items := range values {
		if err := state.SetPresent(path, items); err != nil {
			panic(err)
		}
		fingerprint := formstate.BrowserFingerprint(items)
		parameters := map[string]string{}
		if path == "Tags" {
			parameters["multiple"] = "true"
		}
		fields = append(fields, formstate.FieldContract{
			Path: path, ControlName: path, Omission: formstate.OmissionAccept,
			Codec: "string", CodecVersion: "1", BrowserFingerprint: fingerprint,
			AcceptedBrowserFingerprint: fingerprint, Parameters: parameters,
		})
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        fields,
	}); err != nil {
		panic(err)
	}
	state.SetBaselineFromCurrent(nil)
	codec, err := formstate.NewCodec(formstate.DefaultConfig(formstate.Key{
		ID: "active", Material: bytes.Repeat([]byte{0x42}, 32),
	}))
	if err != nil {
		panic(err)
	}
	meta := formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Touched: []string{"Population"},
		Commands: []formstate.StructuralCommand{{
			Type: formstate.StructuralCommandReorder, Path: "Items",
			Order: []string{"item-a", "item-b"},
		}},
	}
	return state, codec, binding, meta
}

func BenchmarkCheckpointSealOpen(b *testing.B) {
	state, codec, binding, _ := representativeCheckpointFixture()
	token, err := codec.Seal(state, binding)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		token, err := codec.Seal(state, binding)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := codec.Open(token, binding); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(len(token)), "checkpoint-bytes")
}

func BenchmarkRepresentativeCompleteSubmissionBody(b *testing.B) {
	state, codec, binding, meta := representativeCheckpointFixture()
	token, err := codec.Seal(state, binding)
	if err != nil {
		b.Fatal(err)
	}
	encodedMeta, err := formstate.EncodeSubmissionMeta(meta, formstate.DefaultLimits())
	if err != nil {
		b.Fatal(err)
	}
	values := url.Values{
		"Name": {"Toronto"}, "Population": {"2930000"}, "Region": {"ON"},
		"Tags": {"large", "capital", "lake"}, "Enabled": {"true"},
		"StartTime": {"2026-09-16T09:30"}, "_iridium_state": {token},
		"_iridium_meta": {string(encodedMeta)},
	}
	body := values.Encode()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = values.Encode()
	}
	b.ReportMetric(float64(len(body)), "urlencoded-request-bytes")
	b.ReportMetric(float64(len(token)), "checkpoint-bytes")
	b.ReportMetric(float64(len(encodedMeta)), "meta-bytes")
}
