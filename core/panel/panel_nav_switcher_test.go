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
	"github.com/goiridium/iridium/core/context/ctxbase"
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

	if html := render(panel.New(http.NewServeMux())); strings.Contains(html, "data-nav-switcher") {
		t.Error("a panel with the switcher marked it hidden")
	}
	if html := render(panel.New(http.NewServeMux()).HideSidebarSwitcher()); !strings.Contains(html, `data-nav-switcher="false"`) {
		t.Error("a panel without the switcher didn't say so")
	}
}

// The sidebar's style is a browser behaviour, so the shell names it for the
// sidebar. Modern is the default.
func TestTheShellNamesTheSidebarStyle(t *testing.T) {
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

	if html := render(panel.New(http.NewServeMux())); !strings.Contains(html, `data-sidebar-style="modern"`) {
		t.Error("a panel's sidebar isn't modern by default")
	}
	if html := render(panel.New(http.NewServeMux()).SidebarStyle(panel.SidebarTraditional)); !strings.Contains(html, `data-sidebar-style="traditional"`) {
		t.Error("SidebarStyle(SidebarTraditional) didn't make the sidebar traditional")
	}
	if html := render(panel.New(http.NewServeMux()).SidebarStyle(panel.SidebarTraditional).SidebarStyle("rounded")); !strings.Contains(html, `data-sidebar-style="modern"`) {
		t.Error("an unknown style didn't fall back to modern")
	}
}

// SidebarStyleFn picks the style for each request, ahead of SidebarStyle.
func TestSidebarStyleFnPicksTheStylePerRequest(t *testing.T) {
	defaults.RegisterDefaultViews()
	render := func(p *panel.Panel, target string) string {
		t.Helper()
		concrete := p.Resolve(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil))
		var out bytes.Buffer
		ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
		if err := app.AppRoot(concrete, templ.NopComponent).Render(ctx, &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		return out.String()
	}
	p := panel.New(http.NewServeMux()).
		SidebarStyle(panel.SidebarTraditional).
		SidebarStyleFn(func(ctx *ctxbase.Context) (panel.SidebarStyle, error) {
			if ctx.GetRequest().URL.Query().Get("style") == "classic" {
				return panel.SidebarTraditional, nil
			}
			return panel.SidebarModern, nil
		})

	if html := render(p, "/admin"); !strings.Contains(html, `data-sidebar-style="modern"`) {
		t.Error("SidebarStyleFn's modern didn't win over SidebarStyle")
	}
	html := render(p, "/admin?style=classic")
	if !strings.Contains(html, `data-sidebar-style="traditional"`) {
		t.Error("SidebarStyleFn didn't choose traditional for this request")
	}
	if strings.Contains(html, "data-sidebar-controls") {
		t.Error("a request SidebarStyleFn made traditional still has the modern bottom row")
	}
	if html := render(p.SidebarStyleFn(nil), "/admin"); !strings.Contains(html, `data-sidebar-style="traditional"`) {
		t.Error("SidebarStyleFn(nil) didn't go back to SidebarStyle")
	}
}

// The modern sidebar has no top bar on a desktop, so its bottom row carries its
// pin button and the top bar's controls. The traditional sidebar has no row.
func TestTheModernSidebarCarriesTheTopBarControls(t *testing.T) {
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
	// The left sidebar's footer ends where the top navigation's markup begins;
	// that markup has its own copy of the controls.
	row := func(html string) string {
		t.Helper()
		start := strings.Index(html, "data-sidebar-controls")
		end := strings.Index(html, `x-if="showTopContent"`)
		if start < 0 || end < start {
			return ""
		}
		return html[start:end]
	}

	if r := row(render(panel.New(http.NewServeMux()).SidebarStyle(panel.SidebarTraditional))); r != "" {
		t.Error("the traditional sidebar has the bottom row")
	}

	r := row(render(panel.New(http.NewServeMux())))
	pin := strings.Index(r, "data-sidebar-pin")
	theme := strings.Index(r, `x-data="theme_switcher"`)
	switcher := strings.Index(r, "data-sidebar-switcher")
	if pin < 0 || theme < 0 || switcher < 0 {
		t.Fatalf("the bottom row lacks the pin button, theme switcher or position switcher:\n%s", r)
	}
	if pin > theme || pin > switcher {
		t.Error("the pin button isn't first in the row")
	}
	if !strings.Contains(r, `aria-label="Keep the sidebar open"`) {
		t.Error("the pin button has no accessible name")
	}
	if !strings.Contains(r, `x-data="global_sidebar_controls"`) || !strings.Contains(r, `aria-label="Show all controls"`) {
		t.Error("the row lacks its expanding behaviour or its chevron's accessible name")
	}

	if r := row(render(panel.New(http.NewServeMux()).HideThemeSwitcher())); strings.Contains(r, `x-data="theme_switcher"`) {
		t.Error("HideThemeSwitcher didn't remove the switcher from the row")
	}

	r = row(render(panel.New(http.NewServeMux()).HideCollapser()))
	if strings.Contains(r, "data-sidebar-pin") {
		t.Error("HideCollapser didn't remove the pin button")
	}
	if !strings.Contains(r, `x-data="theme_switcher"`) {
		t.Error("HideCollapser removed the rest of the row")
	}

	if r := row(render(panel.New(http.NewServeMux()).HideCollapser().HideThemeSwitcher().HideSidebarSwitcher())); r != "" {
		t.Error("a row with nothing to show was rendered")
	}
}
