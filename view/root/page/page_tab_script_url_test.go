package page

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	corepage "github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
)

// A page tab put its URL into hx-get unchecked, while its href went through
// templ.URL, and htmx runs a js: or javascript: request URL as script. Both
// now use the checked URL.
func TestPageTabNeverSendsAScriptURLToHTMX(t *testing.T) {
	instance := &pages.PanelPageInstance{
		PanelPageConcrete: &pages.PanelPageConcrete{
			TitleStr: "Dashboard",
			PageTabsArr: []pages.PageTabConcrete{
				{Name: "Overview", URL: "/admin/overview", IsActive: true, Visible: true},
				{Name: "Other", URL: "javascript:alert(1)", Visible: true},
			},
		},
		BasePageInstance: &corepage.BasePageInstance{ContentObj: templ.Raw(`<div></div>`)},
	}

	var out bytes.Buffer
	if err := NewPanelPage(instance).Component().Render(context.Background(), &out); err != nil {
		t.Fatalf("render panel page: %v", err)
	}
	html := out.String()
	if strings.Contains(html, "javascript:") {
		t.Fatalf("a page tab kept its script URL: %s", html)
	}
	if !strings.Contains(html, `hx-get="/admin/overview"`) {
		t.Fatalf("a page tab with a safe URL lost it: %s", html)
	}
}
