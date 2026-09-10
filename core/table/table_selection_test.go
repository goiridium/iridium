package table

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxTable"
)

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

func TestClickToSelectDefaultsToEnabledWhenCalled(t *testing.T) {
	table := NewTable[groupedActionTestModel](nil).ClickToSelect()

	if !table.ClickToSelectBool.Get(nil) {
		t.Fatal("expected ClickToSelect() to enable row selection on click")
	}
}

func TestClickToSelectCanBeDisabled(t *testing.T) {
	table := NewTable[groupedActionTestModel](nil).ClickToSelect(false)

	if table.ClickToSelectBool.Get(nil) {
		t.Fatal("expected ClickToSelect(false) to disable row selection on click")
	}
}

func TestClickToSelectCannotBeCombinedWithSingleClickAction(t *testing.T) {
	assertPanics := func(t *testing.T, configure func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatal("expected conflicting single-click configuration to panic")
			}
		}()
		configure()
	}

	assertPanics(t, func() {
		NewTable[groupedActionTestModel](nil).
			Click(func(*ctxTable.TableRowAction[groupedActionTestModel]) error { return nil }).
			ClickToSelect()
	})
	assertPanics(t, func() {
		NewTable[groupedActionTestModel](nil).
			ClickToSelect().
			Click(func(*ctxTable.TableRowAction[groupedActionTestModel]) error { return nil })
	})
}
