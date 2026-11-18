package collections

import "testing"

func TestOptionPairsAKeyWithItsLabel(t *testing.T) {
	if got := Option("open", "Open"); got != (Pair[string, string]{Key: "open", Value: "Open"}) {
		t.Fatalf("Option = %+v", got)
	}
}
