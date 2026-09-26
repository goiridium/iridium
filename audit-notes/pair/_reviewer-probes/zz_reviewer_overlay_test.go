package form

import (
	"testing"
)

type rvProfile struct {
	Bio    string
	Avatar string
}

type rvBase struct {
	Owner string
	Notes string
}

type rvModel struct {
	*rvBase
	ID      uint
	Name    string
	Profile *rvProfile
	Tags    []string
	Meta    map[string]string
}

func TestReviewerOverlayDoesNotWriteIntoRecord(t *testing.T) {
	record := &rvModel{
		rvBase:  &rvBase{Owner: "o", Notes: "n"},
		ID:      1,
		Name:    "old",
		Profile: &rvProfile{Bio: "old bio", Avatar: "a.png"},
		Tags:    []string{"x", "y"},
		Meta:    map[string]string{"k": "v"},
	}
	decoded := &rvModel{
		rvBase:  &rvBase{Owner: "new owner"},
		Name:    "new",
		Profile: &rvProfile{Bio: "new bio"},
	}
	owned := newOwnedPaths()
	owned.add("Name")
	owned.add("Profile.Bio")
	owned.add("Owner")
	got := overlayOwnedFields(record, decoded, owned)
	if got.Name != "new" || got.Profile.Bio != "new bio" || got.Profile.Avatar != "a.png" {
		t.Fatalf("overlay: %+v %+v", got, got.Profile)
	}
	if record.Profile.Bio != "old bio" {
		t.Fatalf("record's profile was written: %+v", record.Profile)
	}
	// rvBase is an unexported embedded pointer: CanSet is false.
	t.Logf("embedded owner after overlay: %q (record %q)", got.Owner, record.Owner)
	if record.Owner != "o" {
		t.Fatalf("record's embedded base was written: %+v", record.rvBase)
	}
}
