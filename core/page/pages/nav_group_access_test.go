package pages_test

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/network/wrapper"
)

func allowIf(allowed bool) func(*ctxpanel.PanelPage) bool {
	return func(*ctxpanel.PanelPage) bool { return allowed }
}

// serveGroup registers group the way the panel does (on every tier of its
// stack) and answers one GET for each target with its status.
func serveGroup(t *testing.T, group *pages.PanelNavGroup, targets ...string) map[string]int {
	t.Helper()
	defaults.RegisterDefaultViews()
	group.NestUnder("")
	mux := http.NewServeMux()
	general := wrapper.NewGeneralMux(mux)
	group.RegisterTieredRoutes(&wrapper.PanelMuxStack{Root: general, Panel: general, Auth: general})
	statuses := map[string]int{}
	for _, target := range targets {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		statuses[target] = response.Code
	}
	return statuses
}

// A navigation group had no Authorize, so restricting a section meant a
// check on each of its pages. A group's checks now guard every page beneath
// it, nested groups included, and stack with the pages' own like middleware.
func TestNavGroupCanAccessGuardsEveryPageBeneathIt(t *testing.T) {
	tests := map[string]struct {
		group, nested, page bool
		want                int
	}{
		"all allow":           {true, true, true, http.StatusOK},
		"group denies":        {false, true, true, http.StatusForbidden},
		"nested group denies": {true, false, true, http.StatusForbidden},
		"page denies":         {true, true, false, http.StatusForbidden},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			group := pages.NewPanelNavGroup("Reports").Authorize(auth.AllowWhen(allowIf(test.group))).Children(
				pages.NewCustomPanelPage("Totals", "/totals"),
				pages.NewPanelNavGroup("More").Authorize(auth.AllowWhen(allowIf(test.nested))).Children(
					pages.NewCustomPanelPage("Ledger", "/ledger").Authorize(auth.AllowWhen(allowIf(test.page))),
				),
			)
			statuses := serveGroup(t, group, "/reports/totals", "/reports/more/ledger")
			if got := statuses["/reports/more/ledger"]; got != test.want {
				t.Errorf("nested page: status %d, want %d", got, test.want)
			}
			wantTotals := http.StatusOK
			if !test.group {
				wantTotals = http.StatusForbidden
			}
			if got := statuses["/reports/totals"]; got != wantTotals {
				t.Errorf("direct page: status %d, want %d", got, wantTotals)
			}
		})
	}
}

// RegisterRoutes, used outside a panel, guards the pages too.
func TestNavGroupCanAccessGuardsUntieredRoutes(t *testing.T) {
	defaults.RegisterDefaultViews()
	group := pages.NewPanelNavGroup("Reports").Authorize(auth.AllowWhen(allowIf(false))).
		Children(pages.NewCustomPanelPage("Totals", "/totals"))
	group.NestUnder("")
	mux := http.NewServeMux()
	group.RegisterRoutes(wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/reports/totals", nil))
	if response.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", response.Code)
	}
}

// A denied group leaves the sidebar, or shows greyed out with its pages
// locked when it asks to (NavShowDenied).
func TestDeniedNavGroupNavigation(t *testing.T) {
	pages.RegisterNavResolvers()
	ctx := ctxpanel.NewPanelPageContext(httptest.NewRequest("GET", "/admin", nil), httptest.NewRecorder())
	build := func(group *pages.PanelNavGroup) *navigation.NavBar {
		group.NestUnder("")
		return navigation.NewNavBarWithContext("/admin", []pages.IPanelNavElement{group}, ctx, nil, nil, nil, nil, navigation.NavTopMenu{}, nil)
	}

	denied := pages.NewPanelNavGroup("Reports").Authorize(auth.AllowWhen(allowIf(false))).
		Children(pages.NewCustomPanelPage("Totals", "/totals"))
	if links := build(denied).Links; len(links) != 0 {
		t.Fatalf("denied group: %d links, want none", len(links))
	}

	shown := pages.NewPanelNavGroup("Reports").Authorize(auth.AllowWhen(allowIf(false))).NavShowDenied().
		Children(pages.NewCustomPanelPage("Totals", "/totals").NavShowDenied())
	links := build(shown).Links
	if len(links) != 1 || !links[0].Link.Locked {
		t.Fatalf("shown group: %d links, want one locked", len(links))
	}
	if subs := links[0].SubGroups; len(subs) != 1 || !subs[0].Link.Locked {
		t.Fatalf("shown group's page: %#v, want it locked", subs)
	}
}
