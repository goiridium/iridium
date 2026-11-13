package filters_test

import (
	"testing"

	"github.com/goiridium/iridium/core/table/filters"
)

func TestFilterPositionsTakeAnOptionalBool(t *testing.T) {
	tf := filters.NewTextFilterConcrete[FilterModel]("name").Pinned().AboveTable().Pinned(false)
	if tf.IsPinned() || !tf.IsAboveTable() {
		t.Errorf("Pinned(false) after Pinned() gave pinned=%v aboveTable=%v", tf.IsPinned(), tf.IsAboveTable())
	}
}

func TestStickyFalseTurnsOffRequiredAndHidden(t *testing.T) {
	tab := filters.NewTabFilterResolvable[FilterModel]("status").Sticky().Sticky(false)
	if tab.RequiredBool || tab.HideFromActiveFiltersBool {
		t.Errorf("Sticky(false) left required=%v hidden=%v", tab.RequiredBool, tab.HideFromActiveFiltersBool)
	}
}
