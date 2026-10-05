package navigation

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/resource"
)

// A nav entry whose route has parameters (a page at /teams/{team}/members, a
// resource whose first page is a record page at {id}/view) was linked with the
// pattern itself, href="/admin/teams/{team}/members", which then answered 404
// or looked up the record "{id}". The request's own route values are filled
// in; an entry the request cannot fill is not linked.
func TestNavLinksFillRouteValuesFromTheRequest(t *testing.T) {
	IPanel.RegisterNavResolvers()
	members := panel.NewCustomPanelPage("Members", "/members").Route("/teams/{team}/members")
	members.CompileRoute("")
	cities := resource.NewResource[struct{}]("Cities").Pages(
		panel.NewCustomPanelPage("Profile", "/profile").Route("/{id}/profile"),
		panel.NewCustomPanelPage("List", "/list"),
	)
	for _, page := range cities.GetSubPages() {
		page.CompileRoute(cities.GetSlug())
	}

	build := func(target string, values map[string]string) map[string]string {
		request := httptest.NewRequest("GET", target, nil)
		for name, value := range values {
			request.SetPathValue(name, value)
		}
		ctx := ctxPanel.NewPanelPageContext(request, httptest.NewRecorder())
		navBar := NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{members, cities}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
		urls := map[string]string{}
		var walk func(groups []*NavLinkGroup)
		walk = func(groups []*NavLinkGroup) {
			for _, group := range groups {
				if strings.Contains(group.Link.URL, "{") {
					t.Errorf("%s: %q links to the route pattern %q", target, group.Link.Name, group.Link.URL)
				}
				if group.Link.Navigable {
					urls[group.Link.Name] = group.Link.URL
				}
				walk(group.SubGroups)
			}
		}
		walk(navBar.Links)
		return urls
	}

	onTeam := build("/admin/teams/5/members", map[string]string{"team": "5"})
	if got := onTeam["Members"]; got != "/admin/teams/5/members" {
		t.Errorf("on a team page, Members links to %q, want /admin/teams/5/members", got)
	}
	if got := onTeam["Cities"]; got != "/admin/cities/list" {
		t.Errorf("Cities links to %q, want its first page it can link, /admin/cities/list", got)
	}

	elsewhere := build("/admin", nil)
	if got, ok := elsewhere["Members"]; ok {
		t.Errorf("without a team, Members links to %q, want no link", got)
	}
	if got := elsewhere["Cities"]; got != "/admin/cities/list" {
		t.Errorf("Cities links to %q, want /admin/cities/list", got)
	}
}
