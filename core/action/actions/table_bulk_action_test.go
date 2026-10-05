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

// htmx joins an array value with commas, so a string key containing a comma
// ("Smith, J") arrived as two unknown ids and was skipped. The table sends
// the ids as a JSON array.
func TestSelectionIDsWithCommasArriveWhole(t *testing.T) {
	ids := uniqueSelectionIDs([]string{`["Smith, J","Lee",""," padded ","Lee"]`})
	want := []string{"Smith, J", "Lee", " padded "}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("got %q, want %q", ids, want)
	}
	// Not an array: read as before.
	if ids := uniqueSelectionIDs([]string{"[7,8"}); !reflect.DeepEqual(ids, []string{"[7", "8"}) {
		t.Errorf("a malformed array is read as comma-separated ids, got %q", ids)
	}
}
