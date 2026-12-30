package resource_test

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/network/wrapper"
)

type accessPerson struct{ ID uint }

func allowIf(allowed bool) func(*ctxpanel.PanelPage) bool {
	return func(*ctxpanel.PanelPage) bool { return allowed }
}

// A resource had no Authorize, so restricting one meant a check on each of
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
			rows := []accessPerson{{ID: 1}}
			people := resource.New[struct{}]("People").Authorize(auth.AllowWhen(allowIf(test.resource))).
				Pages(
					pages.NewCustomPanelPage("List", "/list").Authorize(auth.AllowWhen(allowIf(test.page))),
					pages.NewPanelTablePage("Table", "/table-page", table.New[accessPerson](slicedriver.New(&rows, nil)).ClickToSelect()).
						Authorize(auth.AllowWhen(allowIf(test.page))),
				)
			mux := http.NewServeMux()
			general := wrapper.NewGeneralMux(mux)
			if tiered {
				people.RegisterTieredRoutes(&wrapper.PanelMuxStack{Root: general, Panel: general, Auth: general})
			} else {
				people.RegisterRoutes(general)
			}
			for _, target := range []string{"/people/list", "/people/table-page/table/data", "/people/table-page/table/selection"} {
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
				if response.Code != test.want {
					t.Errorf("%s (tiered %t): %s answered %d, want %d", name, tiered, target, response.Code, test.want)
				}
			}
		}
	}
}

// A denied resource leaves the sidebar unless it asks to be shown greyed out.
func TestDeniedResourceNavigation(t *testing.T) {
	build := func(people *resource.BaseResource[struct{}]) []*navigation.NavLinkGroup {
		pages.RegisterNavResolvers()
		ctx := ctxpanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin", nil), httptest.NewRecorder())
		return navigation.NewNavBarWithContext("/admin", []pages.IPanelNavElement{people}, ctx, nil, nil, nil, nil, navigation.NavTopMenu{}, nil).Links
	}
	denied := resource.New[struct{}]("People").Authorize(auth.AllowWhen(allowIf(false))).
		Pages(pages.NewCustomPanelPage("List", "/list"))
	if links := build(denied); len(links) != 0 {
		t.Fatalf("denied resource: %d links, want none", len(links))
	}
	shown := resource.New[struct{}]("People").Authorize(auth.AllowWhen(allowIf(false))).NavShowDenied().
		Pages(pages.NewCustomPanelPage("List", "/list"))
	if links := build(shown); len(links) != 1 || !links[0].Link.Locked || links[0].Link.Navigable {
		t.Fatalf("shown resource: %#v, want one locked entry with no link", links)
	}
}
