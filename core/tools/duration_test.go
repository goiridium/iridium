package tools

import (
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
)

func withAsserts(t *testing.T, on bool) {
	t.Helper()
	was := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = on
	t.Cleanup(func() { config.Config.EnableInternalAsserts = was })
}

func TestMillisecondsRefusesABareNumber(t *testing.T) {
	withAsserts(t, true)
	defer func() {
		message, _ := recover().(string)
		if !strings.Contains(message, "300*time.Millisecond") {
			t.Fatalf("Milliseconds(300) should panic naming the fix, got %q", message)
		}
		if !strings.Contains(message, "TestMillisecondsRefusesABareNumber") {
			t.Fatalf("the panic should name the caller, got %q", message)
		}
	}()
	Milliseconds(300)
}

func TestMillisecondsOnlyLogsABareNumberWhereAssertsAreOff(t *testing.T) {
	withAsserts(t, false)
	if got := Milliseconds(300); got != 0 {
		t.Fatalf("Milliseconds(300) = %d, want 0", got)
	}
}

func TestMillisecondsTakesEveryRealDuration(t *testing.T) {
	withAsserts(t, true)
	for d, want := range map[time.Duration]int64{
		300 * time.Millisecond: 300,
		time.Millisecond:       1,
		5 * time.Second:        5000,
		0:                      0,
		-time.Second:           -1000,
		-1:                     0,
	} {
		if got := Milliseconds(d); got != want {
			t.Errorf("Milliseconds(%s) = %d, want %d", d, got, want)
		}
	}
}
