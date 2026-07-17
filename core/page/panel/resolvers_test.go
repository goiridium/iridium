package panel

import (
	"testing"

	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func TestSortPageTabNavsKeepsParentFirstThenUsesNavigationOrderAndName(t *testing.T) {
	parent := IPanel.NewPanelNavElement("Parent", "/parent")
	parent.NavOrderInt = 999
	alpha := IPanel.NewPanelNavElement("Alpha", "/parent/alpha")
	alpha.NavOrderInt = 20
	beta := IPanel.NewPanelNavElement("Beta", "/beta")
	beta.NavOrderInt = 10
	gamma := IPanel.NewPanelNavElement("Gamma", "/gamma")
	gamma.NavOrderInt = 10

	got := sortPageTabNavs([]IPanel.IPanelNavElement{parent, alpha, gamma, beta})
	want := []string{"Parent", "Beta", "Gamma", "Alpha"}
	for i, name := range want {
		if got[i].GetName() != name {
			t.Fatalf("tab %d = %q, want %q", i, got[i].GetName(), name)
		}
	}
}

func TestPanelNavElementNavigationTabShortcut(t *testing.T) {
	nav := IPanel.NewPanelNavElement("Details", "/details")
	nav.SetNavigationTabShortcut("Ctrl+Shift+D")

	shortcut := nav.GetNavigationTabShortcut()
	if shortcut == nil || !shortcut.Ctrl || !shortcut.Shift || shortcut.Key != "D" {
		t.Fatalf("unexpected shortcut: %#v", shortcut)
	}
}

func TestPanelNavElementCanHideNavigationTabShortcutHint(t *testing.T) {
	nav := IPanel.NewPanelNavElement("Details", "/details")
	nav.SetNavigationTabShortcut("Ctrl+D")
	nav.HideTabShortcut = true

	if !nav.IsNavigationTabShortcutHidden() {
		t.Fatal("expected navigation tab shortcut hint to be hidden")
	}
	if nav.GetNavigationTabShortcut() == nil {
		t.Fatal("hiding the hint must not disable the shortcut")
	}
}
