package table

import "testing"

func TestDragSelectRowsDefaultsToEnabledWhenCalled(t *testing.T) {
	table := NewTable[groupedActionTestModel](nil).DragSelectRows()

	if !table.DragSelectRowsBool.Get(nil) {
		t.Fatal("expected DragSelectRows() to enable drag selection")
	}
}

func TestDragSelectRowsCanBeDisabled(t *testing.T) {
	table := NewTable[groupedActionTestModel](nil).DragSelectRows(false)

	if table.DragSelectRowsBool.Get(nil) {
		t.Fatal("expected DragSelectRows(false) to disable drag selection")
	}
}
