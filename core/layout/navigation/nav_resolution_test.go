package navigation

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/tools"
	"github.com/iridiumgo/iridium-icons/icon"
)

func testNavCtx() *ctxPanel.PanelPage {
	IPanel.RegisterNavResolvers()
	return ctxPanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin", nil), httptest.NewRecorder())
}

func TestNewNavBarResolvesDynamicMetadata(t *testing.T) {
	ctx := testNavCtx()

	navEle := IPanel.NewPanelNavElement("static", "events")
	tools.SetFieldValue(&navEle.NavigationLabelStr, func(ctx *ctxPanel.PanelPage) string {
		return "dynamic-label"
	})
	tools.SetFieldValue(&navEle.NavigationOrderInt, func(ctx *ctxPanel.PanelPage) int {
		return 42
	})
	dynamicIcon := &icon.Icon{}
	tools.SetFieldValue(&navEle.NavigationIconObj, func(ctx *ctxPanel.PanelPage) *icon.Icon {
		return dynamicIcon
	})
	tools.SetFieldValue(&navEle.NavigationGroupStr, func(ctx *ctxPanel.PanelPage) string {
		return "dynamic-group"
	})
	tools.SetFieldValue(&navEle.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool {
		return true
	})

	navBar := NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{navEle}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 {
		t.Fatalf("links = %d, want 1", len(navBar.Links))
	}
	link := navBar.Links[0].Link
	if link.Name != "dynamic-label" {
		t.Errorf("label = %q, want %q", link.Name, "dynamic-label")
	}
	if link.Icon != dynamicIcon {
		t.Error("icon was not resolved")
	}
	if link.Order != 42 {
		t.Errorf("order = %d, want 42", link.Order)
	}
	if navBar.Links[0].Group != "dynamic-group" {
		t.Errorf("group = %q, want %q", navBar.Links[0].Group, "dynamic-group")
	}
}

func TestNewNavBarResolvesEachElementOnce(t *testing.T) {
	ctx := testNavCtx()
	calls := 0
	navEle := IPanel.NewPanelNavElement("static", "events")
	tools.SetFieldValue(&navEle.NavigationLabelStr, func(*ctxPanel.PanelPage) string {
		calls++
		return "dynamic-label"
	})

	NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{navEle}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if calls != 1 {
		t.Fatalf("navigation label resolver calls = %d, want 1", calls)
	}
}

func TestNewNavBarResolvesStaticMetadataWithRequest(t *testing.T) {
	// A request-less build is impossible now: every nav build happens inside a
	// request. Elements without resolvers must resolve unchanged.
	ctx := testNavCtx()
	static := IPanel.NewPanelNavElement("static", "events")

	navBar := NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{static}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 {
		t.Fatalf("links = %d, want 1", len(navBar.Links))
	}
	if navBar.Links[0].Link.Name != "static" {
		t.Errorf("label = %q, want static %q", navBar.Links[0].Link.Name, "static")
	}
}

func TestNewNavLinkMarksExternalFullURLDestinations(t *testing.T) {
	tests := []struct {
		name     string
		dest     string
		external bool
	}{
		{name: "external URL", dest: "https://example.com/docs", external: true},
		{name: "absolute panel path", dest: "/admin/docs", external: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := panel.NewPanelNavLink("Docs", tt.dest).FullURL()
			resolved := NewNavLink("/admin/", link, testNavCtx())

			if resolved.External != tt.external {
				t.Fatalf("external = %t, want %t for %q", resolved.External, tt.external, tt.dest)
			}
			if resolved.URL != tt.dest {
				t.Fatalf("URL = %q, want %q", resolved.URL, tt.dest)
			}
		})
	}
}

func TestNavigationHiddenFnPrunesFromNavBar(t *testing.T) {
	ctx := testNavCtx()

	hidden := IPanel.NewPanelNavElement("hidden", "secret")
	tools.SetFieldValue(&hidden.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool {
		return false
	})
	visible := IPanel.NewPanelNavElement("visible", "home")

	navBar := NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{hidden, visible}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 {
		t.Fatalf("links = %d, want 1 (only the visible element)", len(navBar.Links))
	}
	if navBar.Links[0].Link.Name != "visible" {
		t.Errorf("surviving link = %q, want %q", navBar.Links[0].Link.Name, "visible")
	}
}

// A locked element leaves the sidebar unless it is shown greyed out. It used
// to stay in every user's sidebar.
func TestLockedElementIsLeftOutUnlessShown(t *testing.T) {
	ctx := testNavCtx()
	deny := func(ctx *ctxPanel.PanelPage) bool { return false }

	denied := IPanel.NewPanelNavElement("denied", "admin-only")
	tools.SetFieldValue(&denied.NavigationAccessBool, deny)
	shown := IPanel.NewPanelNavElement("shown", "reports")
	tools.SetFieldValue(&shown.NavigationAccessBool, deny)
	shown.ShowDeniedNavigationBool = true

	navBar := NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{denied, shown}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 || navBar.Links[0].Link.Name != "shown" {
		t.Fatalf("links = %d, want only the element shown when denied", len(navBar.Links))
	}
	if link := navBar.Links[0].Link; !link.Locked || !link.Visible {
		t.Errorf("shown element: locked %t, visible %t; want both", link.Locked, link.Visible)
	}
}

// What is beneath a locked element is behind its access check, so it is
// locked with it: left out, or greyed out when shown. It used to stay a
// usable link that led to the parent's access-denied error.
func TestLockedParentLocksItsChildren(t *testing.T) {
	ctx := testNavCtx()

	parent := IPanel.NewPanelNavElement("parent", "parent")
	tools.SetFieldValue(&parent.NavigationAccessBool, func(ctx *ctxPanel.PanelPage) bool {
		return false
	})
	parent.ShowDeniedNavigationBool = true
	child := IPanel.NewPanelNavElement("child", "child")
	shownChild := IPanel.NewPanelNavElement("shown child", "shown-child")
	shownChild.ShowDeniedNavigationBool = true
	parent.NavigationChildren = []IPanel.IPanelNavElement{child, shownChild}

	navBar := NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{parent}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 {
		t.Fatalf("links = %d, want 1", len(navBar.Links))
	}
	group := navBar.Links[0]
	if !group.Link.Locked {
		t.Error("expected parent to be locked")
	}
	if len(group.SubGroups) != 1 || group.SubGroups[0].Link.Name != "shown child" || !group.SubGroups[0].Link.Locked {
		t.Errorf("expected only the shown child, locked, got %#v", group.SubGroups)
	}
}

func TestHiddenFnOnChildPrunesChildNotParent(t *testing.T) {
	ctx := testNavCtx()

	parent := IPanel.NewPanelNavElement("parent", "parent")
	child := IPanel.NewPanelNavElement("child", "child")
	tools.SetFieldValue(&child.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool {
		return false
	})
	other := IPanel.NewPanelNavElement("other", "other")
	parent.NavigationChildren = []IPanel.IPanelNavElement{child, other}

	group := newNavLinkGroup("/admin", parent, 0, ctx)
	if len(group.SubGroups) != 1 {
		t.Fatalf("subgroups = %d, want 1 (only the non-hidden child)", len(group.SubGroups))
	}
	if group.SubGroups[0].Link.Name != "other" {
		t.Errorf("surviving child = %q, want %q", group.SubGroups[0].Link.Name, "other")
	}
}

func TestUnlabelledLeafChildIsNotRendered(t *testing.T) {
	ctx := testNavCtx()

	parent := IPanel.NewPanelNavElement("parent", "parent")
	index := IPanel.NewPanelNavElement("", "")
	other := IPanel.NewPanelNavElement("other", "other")
	parent.NavigationChildren = []IPanel.IPanelNavElement{index, other}

	group := newNavLinkGroup("/admin", parent, 0, ctx)
	if len(group.SubGroups) != 1 {
		t.Fatalf("subgroups = %d, want 1 (the unlabelled leaf would render as a blank row)", len(group.SubGroups))
	}
	if group.SubGroups[0].Link.Name != "other" {
		t.Errorf("surviving child = %q, want %q", group.SubGroups[0].Link.Name, "other")
	}
}
