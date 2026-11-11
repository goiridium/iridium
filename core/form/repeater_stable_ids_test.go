package form_test

import (
	"testing"

	"github.com/goiridium/iridium/core/formstate"
)

// A save gave the repeater rows whose stored position changed new item IDs,
// so a change the browser queued while that save was in flight, which still
// names a row by the ID it had, was refused ("That change could not be
// applied"). Rows keep their IDs across a save now; where each row is stored
// is kept beside its ID.
func TestRepeaterRowsKeepTheirIDsAcrossASave(t *testing.T) {
	h := newKeptRowsHarness(t)
	h.rows[0].Items = append(h.rows[0].Items, storedRow(13, "c", "s3"))
	checkpoint, cookies, ids := h.render(t)
	if len(ids) != 3 {
		t.Fatalf("item IDs %v, want three", ids)
	}
	rerendered := h.save(t, checkpoint, cookies, []string{"a", "b", "c"},
		formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: ids[0]})
	expectRows(t, h.rows[0].Items, []keptRow{storedRow(12, "b", "s2"), storedRow(13, "c", "s3")})

	// Queued while the save was in flight: it names row c by the ID it had,
	// and row c is now stored second.
	h.save(t, rerendered, cookies, []string{"b", "c"},
		formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: ids[2]})
	expectRows(t, h.rows[0].Items, []keptRow{storedRow(12, "b", "s2")})
}

// A duplicated row has no stored row of its own: it is saved as a new row,
// and the row it copies keeps its key.
func TestDuplicatedRowDoesNotTakeTheOriginalsKey(t *testing.T) {
	h := newKeptRowsHarness(t)
	checkpoint, cookies, ids := h.render(t)
	h.save(t, checkpoint, cookies, []string{"a", "b"},
		formstate.StructuralCommand{Type: formstate.StructuralCommandDuplicate, Path: "Items", ItemID: ids[0]})
	expectRows(t, h.rows[0].Items, []keptRow{storedRow(11, "a", "s1"), {Note: "a"}, storedRow(12, "b", "s2")})
}
