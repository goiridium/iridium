package resource_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/network/wrapper"
)

func allowIf(allowed bool) func(*ctxPanel.PanelPage) bool {
	return func(*ctxPanel.PanelPage) bool { return allowed }
}

// A resource had no CanAccess, so restricting one meant a check on each of
// its pages. Its checks now guard every page of it and stack with the pages'
// own, on the panel's tiers and on a plain mux.
func TestResourceCanAccessGuardsEveryPage(t *testing.T) {
	defaults.RegisterDefaultViews()
	tests := map[string]struct {
		resource, page bool
		want           int
	}{
		"both allow":      {true, true, http.StatusOK},
		"resource denies": {false, true, http.StatusForbidden},
		"page denies":     {true, false, http.StatusForbidden},
	}
	for name, test := range tests {
		for _, tiered := range []bool{true, false} {
			people := resource.NewResource[struct{}]("People").CanAccess(allowIf(test.resource)).
				Pages(panel.NewCustomPanelPage("List", "/list").CanAccess(allowIf(test.page)))
			mux := http.NewServeMux()
			general := wrapper.NewGeneralMux(mux)
			if tiered {
				people.RegisterTieredRoutes(&wrapper.PanelMuxStack{Root: general, Panel: general, Auth: general})
			} else {
				people.RegisterRoutes(general)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/people/list", nil))
			if response.Code != test.want {
				t.Errorf("%s (tiered %t): status %d, want %d", name, tiered, response.Code, test.want)
			}
		}
	}
}

// A denied resource leaves the sidebar unless it asks to be shown greyed out.
func TestDeniedResourceNavigation(t *testing.T) {
	build := func(people *resource.BaseResource[struct{}]) []*navigation.NavLinkGroup {
		IPanel.RegisterNavResolvers()
		ctx := ctxPanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin", nil), httptest.NewRecorder())
		return navigation.NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{people}, ctx, nil, nil, nil, nil, navigation.NavTopMenu{}, nil).Links
	}
	denied := resource.NewResource[struct{}]("People").CanAccess(allowIf(false)).
		Pages(panel.NewCustomPanelPage("List", "/list"))
	if links := build(denied); len(links) != 0 {
		t.Fatalf("denied resource: %d links, want none", len(links))
	}
	shown := resource.NewResource[struct{}]("People").CanAccess(allowIf(false)).ShowDeniedNavigation().
		Pages(panel.NewCustomPanelPage("List", "/list"))
	if links := build(shown); len(links) != 1 || !links[0].Link.Locked || links[0].Link.Navigable {
		t.Fatalf("shown resource: %#v, want one locked entry with no link", links)
	}
}
