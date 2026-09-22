package actions

import (
	"reflect"
	"testing"
)

func TestUniqueSelectionIDs(t *testing.T) {
	ids := uniqueSelectionIDs([]string{"4, 2", "4", "", "7,2", " 9 "})
	want := []string{"4", "2", "7", "9"}

	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("expected unique IDs in selection order, got %v", ids)
	}
}
