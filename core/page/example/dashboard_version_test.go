package example

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/version"
)

// The starter dashboard showed a hard-coded "v0.1.0" whatever Iridium the app
// was built with. It shows the version the binary recorded.
func TestTheStarterDashboardShowsTheBuildsIridiumVersion(t *testing.T) {
	var rendered bytes.Buffer
	if err := Dashboard().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render dashboard: %v", err)
	}
	html := rendered.String()
	if strings.Contains(html, "v0.1.0") {
		t.Errorf("the dashboard shows the hard-coded v0.1.0:\n%s", html)
	}
	if !strings.Contains(html, version.String()) {
		t.Errorf("the dashboard does not show the build's version %q:\n%s", version.String(), html)
	}
}
