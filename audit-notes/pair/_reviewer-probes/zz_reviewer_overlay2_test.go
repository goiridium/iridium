package form

import "testing"

type RvBase struct {
	Owner string
	Notes string
}

type rvModel2 struct {
	*RvBase
	ID   uint
	Name string
}

func TestReviewerOverlayExportedEmbeddedPointer(t *testing.T) {
	record := &rvModel2{RvBase: &RvBase{Owner: "o", Notes: "n"}, ID: 1, Name: "old"}
	decoded := &rvModel2{RvBase: &RvBase{Owner: "new owner"}, Name: "new"}
	owned := newOwnedPaths()
	owned.add("Owner")
	got := overlayOwnedFields(record, decoded, owned)
	if got.Owner != "new owner" || got.Notes != "n" {
		t.Fatalf("overlay: %+v", got.RvBase)
	}
	if record.Owner != "o" {
		t.Fatalf("record written: %+v", record.RvBase)
	}
	// Decoder check: an exported embedded pointer decodes flattened.
	m, err := FormValuesToType[rvModel2](map[string][]string{"Owner": {"z"}, "Name": {"q"}})
	if err != nil || m.RvBase == nil || m.Owner != "z" {
		t.Fatalf("decode: %v %+v", err, m)
	}
}
