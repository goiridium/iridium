package bootstrap

import (
	"testing"
	"time"
)

// A registration that comes back to its own key would wait for itself; the
// wait is bounded, so it continues instead of hanging the program.
func TestRegistrationThatReentersItsKeyDoesNotHang(t *testing.T) {
	previous := registrationWait
	registrationWait = 20 * time.Millisecond
	t.Cleanup(func() { registrationWait = previous })

	var registrations Registrations
	runs := 0
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		registrations.Do("self", func() {
			runs++
			registrations.Do("self", func() { runs++ })
		})
	}()
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("a registration that re-entered its key hung")
	}
	if runs != 1 {
		t.Fatalf("the registration ran %d times, want 1", runs)
	}

	// Later callers return at once.
	start := time.Now()
	registrations.Do("self", func() { t.Error("registered again") })
	if elapsed := time.Since(start); elapsed > 10*time.Millisecond {
		t.Fatalf("a call after the registration waited %v", elapsed)
	}
}
