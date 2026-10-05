package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/formstate"
)

// A form that stays on the page after saving was answered with the contract
// of the request before the save. A row the save added or duplicated was
// rendered but not declared in it, so saving the rerendered form was refused
// ("This form can no longer be continued"). The rerendered form now declares
// the controls it renders. Removing and reordering rows, which already saved
// again, still do.
func TestRerenderedFormSavesAgainAfterRowChanges(t *testing.T) {
	for name, tc := range map[string]struct {
		command func(ids []string) formstate.StructuralCommand
		again   []string
		want    []keptRow
	}{
		"row added": {
			command: func([]string) formstate.StructuralCommand {
				return formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Items"}
			},
			again: []string{"a", "b", "c"},
			want:  []keptRow{storedRow(11, "a", "s1"), storedRow(12, "b", "s2"), {Note: "c"}},
		},
		"row duplicated": {
			command: func(ids []string) formstate.StructuralCommand {
				return formstate.StructuralCommand{Type: formstate.StructuralCommandDuplicate, Path: "Items", ItemID: ids[0]}
			},
			again: []string{"a", "a2", "b"},
			want:  []keptRow{storedRow(11, "a", "s1"), {Note: "a2"}, storedRow(12, "b", "s2")},
		},
		"row removed": {
			command: func(ids []string) formstate.StructuralCommand {
				return formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: ids[0]}
			},
			again: []string{"b2"},
			want:  []keptRow{storedRow(12, "b2", "s2")},
		},
		"rows reordered": {
			command: func(ids []string) formstate.StructuralCommand {
				return formstate.StructuralCommand{Type: formstate.StructuralCommandReorder, Path: "Items", Order: []string{ids[1], ids[0]}}
			},
			again: []string{"b2", "a2"},
			want:  []keptRow{storedRow(12, "b2", "s2"), storedRow(11, "a2", "s1")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newKeptRowsHarness(t)
			checkpoint, cookies, ids := h.render(t)
			rerendered := h.save(t, checkpoint, cookies, []string{"a", "b"}, tc.command(ids))
			h.save(t, rerendered, cookies, tc.again)
			expectRows(t, h.rows[0].Items, tc.want)
		})
	}
}
