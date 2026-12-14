package pages_test

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/network/wrapper"
)

// servePage registers a compiled page on a fresh mux and serves one request,
// reporting a panic (at registration or while serving) instead of letting it
// end the test binary.
func servePage(t *testing.T, page interface {
	CompileRoute(string)
	RegisterRoutes(wrapper.IMux)
}, method, target string) (response *httptest.ResponseRecorder, panicked any) {
	t.Helper()
	defaults.RegisterDefaultViews()
	response = httptest.NewRecorder()
	func() {
		defer func() { panicked = recover() }()
		page.CompileRoute("")
		mux := http.NewServeMux()
		page.RegisterRoutes(wrapper.NewGeneralMux(mux))
		mux.ServeHTTP(response, httptest.NewRequest(method, target, nil))
	}()
	return response, panicked
}

// A page at the panel root was registered with the pattern "/", which
// net/http treats as a catch-all: every unknown URL under the panel (a
// mistyped link, a stale HTMX route) rendered the root page with a 200
// instead of a 404.
func TestRootPageDoesNotCatchUnknownURLs(t *testing.T) {
	dashboard := pages.NewCustomPanelPage("Dashboard", "/")

	if response, panicked := servePage(t, dashboard, http.MethodGet, "/"); panicked != nil || response.Code != http.StatusOK {
		t.Fatalf("root: status %d, panic %v; want 200", response.Code, panicked)
	}
	for _, target := range []string{"/missing", "/reports/2024"} {
		response, panicked := servePage(t, dashboard, http.MethodGet, target)
		if panicked != nil || response.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, panic %v; want 404", target, response.Code, panicked)
		}
	}
}

// Route slugs lowercased parameter names and turned underscores into dashes:
// Route("/teams/{teamID}") registered {teamid}, so ctx.Param("teamID") was
// always empty, and {team_id} became {team-id}, which net/http refuses at
// boot. A catch-all {path...} lost its dots and matched one segment only.
func TestPageRoutesKeepParameterNames(t *testing.T) {
	for _, test := range []struct {
		route, param, target, want string
	}{
		{"/teams/{teamID}", "teamID", "/teams/42", "Team 42"},
		{"/teams/{team_id}/members", "team_id", "/teams/7/members", "Team 7"},
		{"/files/{path...}", "path", "/files/reports/2024/q1.pdf", "Team reports/2024/q1.pdf"},
	} {
		param := test.param
		page := pages.NewCustomPanelPage("Team", "/team").
			Route(test.route).
			TitleFn(func(ctx *ctxpanel.PanelPage) (string, error) { return "Team " + ctx.Param(param), nil })

		response, panicked := servePage(t, page, http.MethodGet, test.target)
		if panicked != nil {
			t.Errorf("%s: panicked: %v", test.route, panicked)
			continue
		}
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), test.want) {
			t.Errorf("%s: status %d, want 200 with title %q; body %.200q", test.route, response.Code, test.want, response.Body.String())
		}
	}
}

// A stat without an icon (Icon is optional) panicked the stats widget view
// with a nil-pointer dereference halfway through rendering the page.
func TestStatsWidgetRendersStatsWithoutIcons(t *testing.T) {
	visits := stats.New("visits").Stats(
		stats.NewStat("today").Title("Visits today").Description("42"),
	)
	page := pages.NewCustomPanelPage("Dashboard", "/dashboard").HeaderWidgets(visits)

	response, panicked := servePage(t, page, http.MethodGet, "/dashboard")
	if panicked != nil {
		t.Fatalf("rendering the page panicked: %v", panicked)
	}
	if !strings.Contains(response.Body.String(), "Visits today") {
		t.Fatalf("stat missing from the page: %.300q", response.Body.String())
	}
}

// A page tab whose route needs a value the current request lacks (here a list
// page sharing its tabs with a record sub-page) failed to resolve the page
// chrome. The page resolvers used the Must variant, which logs and returns nil,
// and the view then dereferenced the nil page: a panic instead of an error.
func TestPageTabWithUnavailableRouteValueFailsCleanly(t *testing.T) {
	list := pages.NewCustomPanelPage("List", "/list")
	list.SubPages(pages.NewCustomPanelPage("Record", "/{id}"))

	response, panicked := servePage(t, list, http.MethodGet, "/list")
	if panicked != nil {
		t.Fatalf("rendering the page panicked: %v", panicked)
	}
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d for a tab the page cannot link", response.Code, http.StatusInternalServerError)
	}

	// The record page itself has every value its tabs need.
	response, panicked = servePage(t, list, http.MethodGet, "/list/7")
	if panicked != nil || response.Code != http.StatusOK {
		t.Fatalf("record page: status %d, panic %v; want 200", response.Code, panicked)
	}
}

// A denied sub-page shown with NavShowDenied renders as a disabled tab
// without a link; one not shown is not in the tab strip at all.
func TestDeniedSubPageTabsRender(t *testing.T) {
	deny := func(*ctxpanel.PanelPage) bool { return false }
	reports := pages.NewCustomPanelPage("Reports", "/reports")
	reports.SubPages(
		pages.NewCustomPanelPage("Totals", "/totals"),
		pages.NewCustomPanelPage("Payroll", "/payroll").Authorize(auth.AllowWhen(deny)),
		pages.NewCustomPanelPage("Audit trail", "/audit-trail").Authorize(auth.AllowWhen(deny)).NavShowDenied(),
	)

	response, panicked := servePage(t, reports, http.MethodGet, "/reports")
	if panicked != nil || response.Code != http.StatusOK {
		t.Fatalf("status %d, panic %v; want 200", response.Code, panicked)
	}
	body := response.Body.String()
	if !strings.Contains(body, `href="/reports/totals"`) {
		t.Error("the allowed sub-page's tab is missing")
	}
	if strings.Contains(body, "Payroll") {
		t.Error("the denied sub-page's tab is shown")
	}
	locked := regexp.MustCompile(`<button[^>]*role="tab"[^>]*disabled[^>]*>(?s:.*?)Audit trail`)
	if !locked.MatchString(body) || strings.Contains(body, `href="/reports/audit-trail"`) {
		t.Error("the denied sub-page shown greyed out is not a disabled tab without a link")
	}
}
