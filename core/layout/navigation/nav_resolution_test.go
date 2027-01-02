package navigation

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/tools"
)

func testNavCtx() *ctxpanel.PanelPage {
	pages.RegisterNavResolvers()
	return ctxpanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin", nil), httptest.NewRecorder())
}

func TestNewNavBarResolvesDynamicMetadata(t *testing.T) {
	ctx := testNavCtx()

	navEle := pages.NewPanelNavElement("static", "events")
	tools.SetFieldValue(&navEle.NavigationLabelStr, func(ctx *ctxpanel.PanelPage) string {
		return "dynamic-label"
	})
	tools.SetFieldValue(&navEle.NavigationOrderInt, func(ctx *ctxpanel.PanelPage) int {
		return 42
	})
	dynamicIcon := &icon.Icon{}
	tools.SetFieldValue(&navEle.NavigationIconObj, func(ctx *ctxpanel.PanelPage) *icon.Icon {
		return dynamicIcon
	})
	tools.SetFieldValue(&navEle.NavigationGroupStr, func(ctx *ctxpanel.PanelPage) string {
		return "dynamic-group"
	})
	tools.SetFieldValue(&navEle.NavigationVisibleBool, func(ctx *ctxpanel.PanelPage) bool {
		return true
	})

	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{navEle}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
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
	navEle := pages.NewPanelNavElement("static", "events")
	tools.SetFieldValue(&navEle.NavigationLabelStr, func(*ctxpanel.PanelPage) string {
		calls++
		return "dynamic-label"
	})

	NewNavBarWithContext("/admin", []pages.IPanelNavElement{navEle}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if calls != 1 {
		t.Fatalf("navigation label resolver calls = %d, want 1", calls)
	}
}

func TestNewNavBarResolvesStaticMetadataWithRequest(t *testing.T) {
	// A request-less build is impossible now: every nav build happens inside a
	// request. Elements without resolvers must resolve unchanged.
	ctx := testNavCtx()
	static := pages.NewPanelNavElement("static", "events")

	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{static}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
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
			link := pages.NewPanelNavLink("Docs", tt.dest).FullURL()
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

	hidden := pages.NewPanelNavElement("hidden", "secret")
	tools.SetFieldValue(&hidden.NavigationVisibleBool, func(ctx *ctxpanel.PanelPage) bool {
		return false
	})
	visible := pages.NewPanelNavElement("visible", "home")

	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{hidden, visible}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 {
		t.Fatalf("links = %d, want 1 (only the visible element)", len(navBar.Links))
	}
	if navBar.Links[0].Link.Name != "visible" {
		t.Errorf("surviving link = %q, want %q", navBar.Links[0].Link.Name, "visible")
	}
}

// A locked element leaves the sidebar unless it is shown greyed out. It used
// to stay in every user's sidebar. One denied as not found is left out even
// where denied elements are shown, since showing it would say it exists.
func TestLockedElementIsLeftOutUnlessShown(t *testing.T) {
	ctx := testNavCtx()
	deny := func(ctx *ctxpanel.PanelPage) auth.Response { return auth.Deny("") }

	denied := pages.NewPanelNavElement("denied", "admin-only")
	tools.SetFieldValue(&denied.NavigationAccess, deny)
	shown := pages.NewPanelNavElement("shown", "reports")
	tools.SetFieldValue(&shown.NavigationAccess, deny)
	shown.ShowDeniedNavigationBool = true
	unknown := pages.NewPanelNavElement("unknown", "audit")
	tools.SetFieldValue(&unknown.NavigationAccess, func(ctx *ctxpanel.PanelPage) auth.Response { return auth.DenyAsNotFound() })
	unknown.ShowDeniedNavigationBool = true

	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{denied, shown, unknown}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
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

	parent := pages.NewPanelNavElement("parent", "parent")
	tools.SetFieldValue(&parent.NavigationAccess, func(ctx *ctxpanel.PanelPage) auth.Response {
		return auth.Deny("")
	})
	parent.ShowDeniedNavigationBool = true
	child := pages.NewPanelNavElement("child", "child")
	shownChild := pages.NewPanelNavElement("shown child", "shown-child")
	shownChild.ShowDeniedNavigationBool = true
	parent.NavigationChildren = []pages.IPanelNavElement{child, shownChild}

	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{parent}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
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

	parent := pages.NewPanelNavElement("parent", "parent")
	child := pages.NewPanelNavElement("child", "child")
	tools.SetFieldValue(&child.NavigationVisibleBool, func(ctx *ctxpanel.PanelPage) bool {
		return false
	})
	other := pages.NewPanelNavElement("other", "other")
	parent.NavigationChildren = []pages.IPanelNavElement{child, other}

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

	parent := pages.NewPanelNavElement("parent", "parent")
	index := pages.NewPanelNavElement("", "")
	other := pages.NewPanelNavElement("other", "other")
	parent.NavigationChildren = []pages.IPanelNavElement{index, other}

	group := newNavLinkGroup("/admin", parent, 0, ctx)
	if len(group.SubGroups) != 1 {
		t.Fatalf("subgroups = %d, want 1 (the unlabelled leaf would render as a blank row)", len(group.SubGroups))
	}
	if group.SubGroups[0].Link.Name != "other" {
		t.Errorf("surviving child = %q, want %q", group.SubGroups[0].Link.Name, "other")
	}
}

// A group within another stayed in the sidebar as a dead heading when the user
// may open nothing beneath it, where one at the top is left out.
func TestANestedGroupWithNothingBeneathItIsLeftOut(t *testing.T) {
	ctx := testNavCtx()
	denied := func(name string) *pages.PanelNavElement {
		element := pages.NewPanelNavElement(name, name)
		tools.SetFieldValue(&element.NavigationAccess, func(*ctxpanel.PanelPage) auth.Response { return auth.Deny("") })
		return element
	}
	group := func(name string, children ...pages.IPanelNavElement) *pages.PanelNavElement {
		element := pages.NewPanelNavElement(name, name)
		element.Navigable = false
		element.NavigationChildren = children
		return element
	}
	shown := denied("shown")
	shown.ShowDeniedNavigationBool = true

	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{group("settings",
		pages.NewPanelNavElement("general", "general"),
		group("security", denied("keys"), group("audit", denied("log"))),
		group("billing", shown),
	)}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	var names []string
	for _, sub := range navBar.Links[0].SubGroups {
		names = append(names, sub.Link.Name)
	}
	if got := strings.Join(names, ", "); got != "general, billing" {
		t.Errorf("beneath settings: %s; want general, billing", got)
	}
}
