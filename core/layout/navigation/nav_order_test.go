package navigation

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// Entries of the same order keep the order they were registered in: every
// navigation sort is stable, and nothing reorders ties by name.
func TestNavEntriesOfTheSameOrderKeepRegistrationOrder(t *testing.T) {
	entry := func(key string) *NavLinkGroup {
		return &NavLinkGroup{Order: 1, Link: &NavLink{Name: "Reports", Key: key}}
	}
	bar := &NavBar{Links: []*NavLinkGroup{entry("/admin/reports-b"), entry("/admin/reports-a")}}
	bar.Links[0].SubGroups = []*NavLinkGroup{entry("/admin/reports-b/z"), entry("/admin/reports-b/y")}

	bar.Sort()

	if bar.Links[0].Link.Key != "/admin/reports-b" || bar.Links[1].Link.Key != "/admin/reports-a" {
		t.Fatalf("top-level order = %s, %s", bar.Links[0].Link.Key, bar.Links[1].Link.Key)
	}
	sub := bar.Links[0].SubGroups
	if sub[0].Link.Key != "/admin/reports-b/z" || sub[1].Link.Key != "/admin/reports-b/y" {
		t.Fatalf("nested order = %s, %s", sub[0].Link.Key, sub[1].Link.Key)
	}
}

// Pages without a NavigationOrder were sorted by a hash of their name, so the
// default sidebar order was stable but arbitrary: neither the order they were
// registered in (as PanelItems promised) nor alphabetical. They keep their
// registration order, and NavigationOrder still moves an entry.
func TestTheSidebarFollowsRegistrationOrderByDefault(t *testing.T) {
	IPanel.RegisterNavResolvers()
	var pages []IPanel.IPanelNavElement
	for _, name := range []string{"Zeta", "Alpha", "Mid", "Beta"} {
		page := panel.NewCustomPanelPage(name, "/"+name)
		page.CompileRoute("")
		pages = append(pages, page)
	}
	pages[3].(*panel.CustomPanelPage).NavigationOrder(5)
	ctx := ctxPanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin", nil), httptest.NewRecorder())
	navBar := NewNavBarWithContext("/admin", pages, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)

	var got []string
	for _, link := range navBar.Links {
		got = append(got, link.Link.Name)
	}
	want := []string{"Beta", "Zeta", "Alpha", "Mid"}
	if len(got) != len(want) {
		t.Fatalf("sidebar %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sidebar %v, want %v", got, want)
		}
	}
}
