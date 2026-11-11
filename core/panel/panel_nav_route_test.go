package panel_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	pagepanel "github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/routes"
)

type navRouteUser struct{ id uint }

func (u navRouteUser) GetID() uint                                { return u.id }
func (u navRouteUser) GetIdentifier() string                      { return "user" }
func (u navRouteUser) GetPasswordHash() string                    { return "" }
func (u navRouteUser) GetByID(uint) (user.IUser, error)           { return u, nil }
func (u navRouteUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }

// teamPanel serves an admin panel whose sidebar links to /teams/{team}/members,
// signed in as the user the X-Test-User header names.
func teamPanel(t *testing.T) *http.ServeMux {
	t.Helper()
	defaults.RegisterDefaultViews()
	previous := config.Config
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	config.Config = cfg
	t.Cleanup(func() { config.Config = previous })

	signedIn := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, _ := strconv.Atoi(r.Header.Get("X-Test-User"))
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.User, user.IUser(navRouteUser{id: uint(id)}))))
		})
	}
	base := http.NewServeMux()
	panel.NewPanel(base).Path("admin").
		Middleware(signedIn).
		PanelMiddleware(middleware.Spa).
		PanelItems(
			pagepanel.NewCustomPanelPage("Dashboard", "/dashboard"),
			pagepanel.NewCustomPanelPage("Members", "/members").Route("/teams/{team}/members"),
			pagepanel.NewCustomPanelPage("Archive", "/archive").Route("/projects/{project}/archive").NavigationHidden().
				CanAccess(func(*ctxPanel.PanelPage) bool { return false }),
		).
		RegisterRoutes()
	return base
}

// navigate makes the request a sidebar link or history restore makes.
func navigate(base *http.ServeMux, target string, userID int) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Target", "div#content")
	request.Header.Set("HX-Current-URL", "http://example.com/admin/dashboard")
	request.Header.Set("X-Test-User", strconv.Itoa(userID))
	response := httptest.NewRecorder()
	base.ServeHTTP(response, request)
	return response
}

// refreshNav makes the sidebar's refresh request (iridium-nav-refresh).
func refreshNav(base *http.ServeMux, token, currentURL string, userID int) string {
	request := httptest.NewRequest(http.MethodGet, "/admin"+routes.NavRoute, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", currentURL)
	request.Header.Set("X-Test-User", strconv.Itoa(userID))
	if token != "" {
		request.Header.Set(routes.NavRouteHeader, token)
	}
	response := httptest.NewRecorder()
	base.ServeHTTP(response, request)
	return response.Body.String()
}

// The sidebar fills a link's route values ({team}) from the request it is
// built for. Navigating swaps only the content, so the sidebar kept the values
// of the last full page load, and its refresh (GET <panel>/ir/nav) had none
// and dropped the link. A page response now carries a signed copy of its
// values, and the refresh fills the link from it.
func TestTheSidebarRefreshFillsTheShownPagesRouteValues(t *testing.T) {
	base := teamPanel(t)

	response := navigate(base, "/admin/teams/7/members", 1)
	token := response.Header().Get(routes.NavRouteHeader)
	if response.Code != http.StatusOK || token == "" {
		t.Fatalf("the page response (status %d) carried no route values", response.Code)
	}

	html := refreshNav(base, token, "http://example.com/admin/teams/7/members", 1)
	if !strings.Contains(html, `href="/admin/teams/7/members"`) {
		t.Fatalf("the refreshed sidebar has no link to team 7's members:\n%s", html)
	}
	if !strings.Contains(html, `data-nav-route="`+token+`"`) || !strings.Contains(html, `data-nav-route-params="team"`) {
		t.Error("the refreshed sidebar doesn't carry the values it was built from and the names its links use")
	}
}

// The refresh fills route values only from a token a page response issued to
// this user. A URL the browser names (HX-Current-URL) is not enough: the
// page's own checks never ran for it, and the sidebar's labels, badges and
// access checks would run with values the user may not see.
func TestTheSidebarRefreshTakesRouteValuesOnlyFromThePage(t *testing.T) {
	base := teamPanel(t)
	token := navigate(base, "/admin/teams/7/members", 1).Header().Get(routes.NavRouteHeader)
	if token == "" {
		t.Fatal("the page response carried no route values")
	}

	if html := refreshNav(base, "", "http://example.com/admin/teams/5/members", 1); strings.Contains(html, "/admin/teams/5/members") {
		t.Error("the refresh took route values from HX-Current-URL")
	}
	if html := refreshNav(base, token, "", 2); strings.Contains(html, "/admin/teams/7/members") {
		t.Error("another user's token filled the sidebar")
	}

	payload, signature, _ := strings.Cut(token, ".")
	claims, _ := base64.RawURLEncoding.DecodeString(payload)
	forged := base64.RawURLEncoding.EncodeToString(bytes.Replace(claims, []byte(`"7"`), []byte(`"5"`), 1)) + "." + signature
	if html := refreshNav(base, forged, "", 1); strings.Contains(html, "/admin/teams/5/members") {
		t.Error("a token with altered values filled the sidebar")
	}

	denied := navigate(base, "/admin/projects/9/archive", 1)
	if denied.Code != http.StatusForbidden || denied.Header().Get(routes.NavRouteHeader) != "" {
		t.Errorf("a page that refused the request (status %d) still vouched for its values", denied.Code)
	}
}
