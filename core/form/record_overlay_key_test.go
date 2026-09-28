package form

import (
	"reflect"
	"testing"
)

type idKeyedRow struct {
	ID   uint
	Note string
}

type codeKeyedRow struct {
	Code string
	Note string
}

func (r *codeKeyedRow) GetID() string { return r.Code }

// Saving a repeater row loaded from the record keeps its stored key, whatever
// the draft holds for it (an ID field, or the field a GetID method reads);
// the row's other shown fields still come from the draft.
func TestRestoredRowKeepsItsStoredKey(t *testing.T) {
	owned := newOwnedPaths()
	owned.add("ID")
	owned.add("Code")
	owned.add("Note")

	stored := []idKeyedRow{{ID: 11, Note: "a"}, {ID: 12, Note: "b"}}
	draft := idKeyedRow{ID: 12, Note: "changed"}
	restoreRow(reflect.ValueOf(&draft).Elem(), reflect.ValueOf(stored).Index(0), owned)
	if draft != (idKeyedRow{ID: 11, Note: "changed"}) {
		t.Errorf("ID-keyed row saved as %+v, want ID 11 with the new note", draft)
	}

	codes := []*codeKeyedRow{{Code: "A-1", Note: "a"}, {Code: "B-2", Note: "b"}}
	pointed := &codeKeyedRow{Code: "B-2", Note: "changed"}
	restoreRow(reflect.ValueOf(&pointed).Elem(), reflect.ValueOf(codes).Index(0), owned)
	if *pointed != (codeKeyedRow{Code: "A-1", Note: "changed"}) {
		t.Errorf("GetID-keyed row saved as %+v, want code A-1 with the new note", *pointed)
	}
	if *codes[0] != (codeKeyedRow{Code: "A-1", Note: "a"}) {
		t.Errorf("the stored row itself changed: %+v", *codes[0])
	}
}
