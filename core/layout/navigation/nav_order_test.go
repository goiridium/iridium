package navigation

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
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

// Pages without a NavOrder were sorted by a hash of their name, so the
// default sidebar order was stable but arbitrary: neither the order they were
// registered in (as PanelItems promised) nor alphabetical. They keep their
// registration order, and NavOrder still moves an entry.
func TestTheSidebarFollowsRegistrationOrderByDefault(t *testing.T) {
	pages.RegisterNavResolvers()
	var elements []pages.IPanelNavElement
	for _, name := range []string{"Zeta", "Alpha", "Mid", "Beta"} {
		page := pages.NewCustomPanelPage(name, "/"+name)
		page.CompileRoute("")
		elements = append(elements, page)
	}
	elements[3].(*pages.CustomPanelPage).NavOrder(5)
	ctx := ctxpanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin", nil), httptest.NewRecorder())
	navBar := NewNavBarWithContext("/admin", elements, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)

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

// A resource's group carries the URL all its pages live under, so the
// sidebar can open it on a record page that isn't a link in it.
func TestAResourceGroupKnowsItsBranch(t *testing.T) {
	pages.RegisterNavResolvers()
	cities := resource.New[struct{}]("Cities").Pages(pages.NewCustomPanelPage("List", "/list"))
	for _, page := range cities.GetSubPages() {
		page.CompileRoute(cities.GetSlug())
	}
	ctx := ctxpanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin/cities/1/view", nil), httptest.NewRecorder())
	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{cities}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 || navBar.Links[0].BranchPrefix != "/admin/cities" {
		t.Fatalf("the resource group's branch is %q, want /admin/cities", navBar.Links[0].BranchPrefix)
	}
}

// Every page of the panel is under a resource at its root, which was open on
// all of them.
func TestAResourceAtThePanelsRootIsNotTheBranchOfEveryPage(t *testing.T) {
	pages.RegisterNavResolvers()
	cities := resource.New[struct{}]("Cities").Slug("").Pages(pages.NewCustomPanelPage("List", "/"))
	for _, page := range cities.GetSubPages() {
		page.CompileRoute(cities.GetSlug())
	}
	ctx := ctxpanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin/orders", nil), httptest.NewRecorder())
	navBar := NewNavBarWithContext("/admin", []pages.IPanelNavElement{cities}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 || navBar.Links[0].BranchPrefix != "" {
		t.Fatalf("the root resource's branch is %q, want none", navBar.Links[0].BranchPrefix)
	}
}
