package iridium

import (
	"testing"

	"github.com/goiridium/iridium/core/version"
)

// Version() returned a hard-coded "0.1.0" that no release updated. It returns
// the release Go recorded in the build info.
func TestVersionIsTheRecordedRelease(t *testing.T) {
	if got, want := Version(), version.String(); got != want {
		t.Fatalf("Version() = %q, want %q", got, want)
	}
}
