package table

import (
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
)

func TestDuplicateTableRowIDsReturnsEachDuplicateOnce(t *testing.T) {
	rows := []driver.ListQueryResultRow[struct{}]{
		{ID: "first"},
		{ID: "second"},
		{ID: "first"},
		{ID: "first"},
		{ID: ""},
		{ID: ""},
	}

	duplicates := duplicateTableRowIDs(rows)
	if expected := []string{"first", ""}; !reflect.DeepEqual(duplicates, expected) {
		t.Fatalf("expected duplicate IDs %q, got %q", expected, duplicates)
	}
}

func TestDuplicateTableRowIDsAllowsUniqueRows(t *testing.T) {
	rows := []driver.ListQueryResultRow[struct{}]{
		{ID: "first"},
		{ID: "second"},
	}

	if duplicates := duplicateTableRowIDs(rows); len(duplicates) != 0 {
		t.Fatalf("expected no duplicate IDs, got %q", duplicates)
	}
}
