package panel_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
)

// Reviewer probe (L2, 97397e9c): the sidebar is rebuilt only on full loads and
// on the nav-refresh fragment (GET <panel>/ir/nav). The fragment's request is
// the nav route, not the page, so it has no {team} value.
func TestReviewerNavRefreshOnPatternedPage(t *testing.T) {
	defaults.RegisterDefaultViews()
	members := pagepanel.NewCustomPanelPage("Members", "/members").Route("/teams/{team}/members")
	plain := pagepanel.NewCustomPanelPage("Dashboard", "/dashboard")
	base := http.NewServeMux()
	p := panel.NewPanel(base).Path("admin").PanelItems(plain, members)
	p.RegisterRoutes()

	// Full load of the team page: the shell's sidebar is built from this request.
	full := httptest.NewRequest(http.MethodGet, "/admin/teams/5/members", nil)
	full.SetPathValue("team", "5")
	var fullLinks []string
	for _, group := range p.Resolve(httptest.NewRecorder(), full).GetNavBar().Links {
		fullLinks = append(fullLinks, group.Link.Name+"="+group.Link.URL)
	}
	t.Logf("full load of /admin/teams/5/members: %v", fullLinks)

	// Nav refresh while on the team page (iridium-nav-refresh trigger).
	refresh := httptest.NewRequest(http.MethodGet, "/admin/ir/nav", nil)
	refresh.Header.Set("HX-Request", "true")
	refresh.Header.Set("HX-Current-URL", "http://example.com/admin/teams/5/members")
	response := httptest.NewRecorder()
	base.ServeHTTP(response, refresh)
	body, _ := io.ReadAll(response.Body)
	html := string(body)
	t.Logf("nav refresh: status %d, has Dashboard %v, has Members %v, has /admin/teams/5/members %v",
		response.Code, strings.Contains(html, "Dashboard"), strings.Contains(html, "Members"), strings.Contains(html, "/admin/teams/5/members"))
	if !strings.Contains(html, "/admin/teams/5/members") {
		t.Errorf("the nav refresh on /admin/teams/5/members dropped the Members link")
	}
}
