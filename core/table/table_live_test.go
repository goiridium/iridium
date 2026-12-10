package table

import "testing"

func TestLiveIsOptIn(t *testing.T) {
	table := New[struct{}](nil)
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

func TestLivePulseIsOnByDefault(t *testing.T) {
	table := New[struct{}](nil)
	if !table.LivePulseBool.Get(nil) {
		t.Fatal("expected the live indicator to pulse by default")
	}

	table.LivePulse(false)
	if table.LivePulseBool.Get(nil) {
		t.Fatal("expected LivePulse(false) to stop the pulse")
	}

	table.LivePulse()
	if !table.LivePulseBool.Get(nil) {
		t.Fatal("expected LivePulse() to turn the pulse back on")
	}
}
