package panel

import (
	"net/http"
	"testing"
)

func TestPanelHeaderDefaults(t *testing.T) {
	p := NewPanel(http.NewServeMux())

	if p.topBarVisibility != TopBarVisible {
		t.Fatalf("expected top bar to be visible by default, got %q", p.topBarVisibility)
	}
	if p.hideCollapser || p.hideThemeSwitcher || p.hideSidebarSwitcher {
		t.Fatal("expected built-in header controls to be visible by default")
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
