package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
)

func TestPanelHeaderDefaults(t *testing.T) {
	p := NewPanel(http.NewServeMux())

	if p.topBarVisibility != TopBarVisible {
		t.Fatalf("expected top bar to be visible by default, got %q", p.topBarVisibility)
	}
	if p.hideCollapser || p.hideThemeSwitcher || p.hideSidebarSwitcher {
		t.Fatal("expected built-in header controls to be visible by default")
	}
	if p.GetNavStyle() != NavLeft {
		t.Fatalf("expected left navigation by default, got %q", p.GetNavStyle())
	}
}

func TestPanelRevealTopBarFnResolvesPerRequest(t *testing.T) {
	p := NewPanel(http.NewServeMux()).RevealTopBarFn(func(ctx *ircontext.Context) bool {
		return ctx.Request.Header.Get("X-Reveal-Top-Bar") == "true"
	})

	hiddenRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := p.resolveTopBarVisibility(httptest.NewRecorder(), hiddenRequest); got != TopBarVisible {
		t.Fatalf("expected the top bar to remain visible, got %q", got)
	}

	revealableRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	revealableRequest.Header.Set("X-Reveal-Top-Bar", "true")
	if got := p.resolveTopBarVisibility(httptest.NewRecorder(), revealableRequest); got != TopBarRevealable {
		t.Fatalf("expected a revealable top bar, got %q", got)
	}
}

func TestPanelHeaderConfiguration(t *testing.T) {
	p := NewPanel(http.NewServeMux()).
		RevealTopBar().
		HideCollapser().
		HideThemeSwitcher().
		HideSidebarSwitcher()

	if p.topBarVisibility != TopBarRevealable {
		t.Fatalf("expected revealable top bar, got %q", p.topBarVisibility)
	}
	if !p.hideCollapser || !p.hideThemeSwitcher || !p.hideSidebarSwitcher {
		t.Fatal("expected all built-in header controls to be hidden")
	}
	if components := GetDefaultHeaderTemplComponents(p.hideThemeSwitcher, p.hideSidebarSwitcher); len(components) != 0 {
		t.Fatalf("expected built-in right header actions to be removed, got %d", len(components))
	}

	p.HideTopBar()
	if p.topBarVisibility != TopBarHidden {
		t.Fatalf("expected hidden top bar, got %q", p.topBarVisibility)
	}
}

func TestPanelNavTopCallbackUsesStandardAction(t *testing.T) {
	p := NewPanel(http.NewServeMux()).NavTopCallback(func(ctx *ctxAction.Action) error { return nil })
	if p.navTopAction == nil {
		t.Fatal("expected the navigation top callback to register an action")
	}
}
