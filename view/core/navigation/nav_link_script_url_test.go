package navigation

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	coreNav "github.com/iridiumgo/iridium/core/layout/navigation"
)

// A navigation group's link put its URL into hx-get unchecked, while its
// href went through templ.URL, and htmx runs a js: or javascript: request URL
// as script. Both now use the checked URL.
func TestNavigationGroupLinkNeverSendsAScriptURLToHTMX(t *testing.T) {
	group := &coreNav.NavLinkGroup{
		Link: &coreNav.NavLink{Name: "Events", URL: "javascript:alert(1)", Navigable: true},
	}

	var rendered bytes.Buffer
	if err := NavLinkGroupTrigger(group, templ.URL(group.Link.URL)).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render group trigger: %v", err)
	}
	if html := rendered.String(); strings.Contains(html, "javascript:") {
		t.Fatalf("the group's link kept its script URL: %s", html)
	}
}
