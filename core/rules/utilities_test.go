package rules

import "testing"

func TestGetDecimalPlaces(t *testing.T) {
	tt := map[int]float64{
		1: 23.1,
		3: 3.001,
		0: 23,
		5: 0.00001,
	}
	for expected, flt := range tt {
		places := GetDecimalPlaces(flt)
		if expected != places {
			t.Fatalf("expected %d, got %d", expected, places)
		}
	}
}

func TestSummarizeList(t *testing.T) {
	// At or below the cap: joined verbatim, no summary suffix.
	short := []string{"a", "b", "c"}
	if got := summarizeList(nil, short); got != "a, b, c" {
		t.Fatalf("short list: got %q", got)
	}
	exactly := []string{"a", "b", "c", "d", "e"}
	if got := summarizeList(nil, exactly); got != "a, b, c, d, e" {
		t.Fatalf("exactly-cap list: got %q", got)
	}

	// Above the cap: first maxListItemsInMessage shown + "(+N more)".
	long := []string{"a", "b", "c", "d", "e", "f", "g"}
	want := "a, b, c, d, e … (+2 more)"
	if got := summarizeList(nil, long); got != want {
		t.Fatalf("long list: got %q want %q", got, want)
	}

	// The summary is in the reader's language.
	want = "a, b, c, d, e … (+2 de plus)"
	if got := summarizeList(localeFieldContext("fr"), long); got != want {
		t.Fatalf("long list in French: got %q want %q", got, want)
	}
}
