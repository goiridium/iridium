package views

import "testing"

func TestTableRowViewNamesAreDistinct(t *testing.T) {
	if TableViewRow == TableRow {
		t.Fatalf("table row fragment view and table row component view must use separate names")
	}
}
