package panel

import (
	"net/http"
	"testing"
)

func TestPanelHideBuildersTakeAnOptionalBool(t *testing.T) {
	p := NewPanel(http.NewServeMux()).HideCollapser().HideCollapser(false).HideThemeSwitcher(false).NavTopHidden(false)
	if p.hideCollapser || p.hideThemeSwitcher || p.NavTopMenu.HiddenBool {
		t.Errorf("Hide…(false) left hideCollapser=%v hideThemeSwitcher=%v navTopHidden=%v",
			p.hideCollapser, p.hideThemeSwitcher, p.NavTopMenu.HiddenBool)
	}
	if v := NewPanel(http.NewServeMux()).HideTopBar().HideTopBar(false).topBarVisibility; v != TopBarVisible {
		t.Errorf("HideTopBar(false) left the top bar %q", v)
	}
	if v := NewPanel(http.NewServeMux()).RevealTopBar().HideTopBar(false).topBarVisibility; v != TopBarRevealable {
		t.Errorf("HideTopBar(false) changed a revealable top bar to %q", v)
	}
}
