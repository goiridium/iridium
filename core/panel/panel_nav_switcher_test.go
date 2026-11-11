package panel_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/view/root/app"
)

// The sidebar applied a saved position even in a panel that hides the
// switcher, so its NavStyle could never come back. The shell tells it the
// switcher is hidden.
func TestTheShellSaysWhenTheSidebarSwitcherIsHidden(t *testing.T) {
	defaults.RegisterDefaultViews()
	render := func(p *panel.Panel) string {
		t.Helper()
		concrete := p.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/admin", nil))
		var out bytes.Buffer
		ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
		if err := app.AppRoot(concrete, templ.NopComponent).Render(ctx, &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		return out.String()
	}

	if html := render(panel.NewPanel(http.NewServeMux())); strings.Contains(html, "data-nav-switcher") {
		t.Error("a panel with the switcher marked it hidden")
	}
	if html := render(panel.NewPanel(http.NewServeMux()).HideSidebarSwitcher()); !strings.Contains(html, `data-nav-switcher="false"`) {
		t.Error("a panel without the switcher didn't say so")
	}
}
