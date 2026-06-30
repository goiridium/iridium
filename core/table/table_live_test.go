package table

import "testing"

func TestLiveIsOptIn(t *testing.T) {
	table := NewTable[struct{}](nil)
	if table.LiveBool.Get(nil) {
		t.Fatal("expected live updates to be disabled by default")
	}

	table.Live()
	if !table.LiveBool.Get(nil) {
		t.Fatal("expected Live to enable live updates")
	}

	table.Live(false)
	if table.LiveBool.Get(nil) {
		t.Fatal("expected Live(false) to disable live updates")
	}
}
