package notification

import (
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
)

// TimeoutMs(5000) migrated by deleting "Ms" still compiles, as 5000
// nanoseconds, and would round to zero: a toast that never closes.
func TestTimeoutRefusesABareNumber(t *testing.T) {
	was := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = was })

	if got := New("Saved").Timeout(5 * time.Second).TimeoutMsInt; got != 5000 {
		t.Fatalf("Timeout(5s) stored %d ms, want 5000", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("Timeout(5000) should be refused: it is 5000 nanoseconds")
		}
	}()
	New("Saved").Timeout(5000)
}
