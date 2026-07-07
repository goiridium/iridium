package table

import "testing"

func TestRowAttributesIncludeKeyboardNavigationHooks(t *testing.T) {
	row := &TableRowInstance[struct{}]{ID: "42", IsSelectable: true}
	attributes := row.RowAttributesMerged()

	if attributes["tabindex"] != "-1" {
		t.Fatalf("expected rows to be programmatically focusable, got %#v", attributes["tabindex"])
	}
	if attributes["@pointerdown"] != "activateTableRowFromEvent" {
		t.Fatalf("expected pointer activation hook, got %#v", attributes["@pointerdown"])
	}
	if attributes["data-row-selectable"] != true {
		t.Fatal("expected selectable row marker")
	}
}
