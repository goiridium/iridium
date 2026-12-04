package navigation

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	coreNav "github.com/goiridium/iridium/core/layout/navigation"
)

// AppDescription defaulted to "v0.1.0", which every new app showed under its
// name as if it were the app's or Iridium's version. It defaults to empty, and
// an empty description renders no line.
func TestAnAppWithNoDescriptionShowsNoLineUnderItsName(t *testing.T) {
	if got := config.New().AppDescription; got != "" {
		t.Errorf("AppDescription defaults to %q, want empty", got)
	}

	var rendered bytes.Buffer
	menu := &coreNav.NavTopMenu{TitleStr: "My App"}
	if err := NavTopMenuContent(menu).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render top menu: %v", err)
	}
	if html := rendered.String(); strings.Contains(html, "ir-nav-top-desc") {
		t.Errorf("an empty description still renders its line:\n%s", html)
	}

	rendered.Reset()
	menu.DescriptionStr = "Back office"
	if err := NavTopMenuContent(menu).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render top menu: %v", err)
	}
	if html := rendered.String(); !strings.Contains(html, "Back office") {
		t.Errorf("a description is not shown:\n%s", html)
	}
}
