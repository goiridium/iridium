package iridium

import (
	"strings"
	"testing"
)

// The start-up banner printed a hard-coded v0.0.1, whatever the release. It
// prints the release it is given, which Serve reads from the build info.
func TestStartupBannerShowsTheRelease(t *testing.T) {
	banner := startupBanner("http://localhost:3333", "", "v0.1.0-beta.1")
	if !strings.Contains(banner, "v0.1.0-beta.1") || strings.Contains(banner, "v0.0.1") {
		t.Fatalf("banner = %q, want the given release", banner)
	}
}
