package panel_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/middleware"
)

type homeUser struct{ id string }

func (u *homeUser) GetID() string { return u.id }

func refusedPage(*ctxpanel.PanelPage) (auth.Response, error) { return auth.Deny(""), nil }

func getHome(mux http.Handler, header http.Header, cookies ...*http.Cookie) *http.Response {
	request := httptest.NewRequest(http.MethodGet, "/ops", nil)
	for name, values := range header {
		request.Header[name] = values
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response.Result()
}

// A panel with no page at its root answered the root with a 404, where the
// logo, an error page's link and a sign-in all lead. It opens the first page
// the sidebar shows the user.
func TestAPanelWithNoPageAtItsRootOpensItsFirstPage(t *testing.T) {
	defaults.RegisterDefaultViews()
	mux := http.NewServeMux()
	panel.New(mux).Path("ops").
		PanelMiddleware(middleware.Spa, middleware.ErrorPages).
		PanelItems(
			pages.NewCustomPanelPage("Payroll", "/payroll").Authorize(refusedPage),
			pages.NewCustomPanelPage("Drafts", "/drafts").NavHidden(),
			pages.NewPanelNavLink("Home", "/"),
			pages.NewPanelNavLink("Log out", "/logout"),
			pages.NewCustomPanelPage("Reports", "/reports"),
			pages.NewPanelNavGroup("Sales").NavOrder(1).Children(
				pages.NewCustomPanelPage("Refunds", "/refunds").Authorize(refusedPage),
				pages.NewCustomPanelPage("Orders", "/orders"),
			),
		).
		NavShowDenied().
		RegisterRoutes()

	response := getHome(mux, nil)
	if got := response.Header.Get("Location"); response.StatusCode != http.StatusSeeOther || got != "/ops/sales/orders" {
		t.Errorf("GET /ops = %d to %q, want 303 to the first page, /ops/sales/orders", response.StatusCode, got)
	}

	// The logo's click is htmx's, which shows the page in the panel it is on.
	response = getHome(mux, http.Header{"Hx-Request": {"true"}, "Hx-Target": {"#content"}})
	var location struct{ Path, Target string }
	if err := json.Unmarshal([]byte(response.Header.Get("HX-Location")), &location); err != nil {
		t.Fatalf("GET /ops through htmx = %d with HX-Location %q: %v", response.StatusCode, response.Header.Get("HX-Location"), err)
	}
	if location.Path != "/ops/sales/orders" || location.Target != "#content" {
		t.Errorf("htmx is sent to %+v, want /ops/sales/orders in #content", location)
	}

	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/ops/sales/orders", nil))
	if page.Code != http.StatusOK {
		t.Errorf("the page the root opens answers %d, want 200", page.Code)
	}
}

// A page at the root is still the one that is shown there, and a panel whose
// pages the user may not see has nothing to open: its root is not found, and
// not a redirect that comes back to it.
func TestAPanelsRootIsLeftToItsOwnPage(t *testing.T) {
	defaults.RegisterDefaultViews()
	for name, c := range map[string]struct {
		items  []pages.IPanelItem
		status int
	}{
		"a page at the root": {[]pages.IPanelItem{
			pages.NewCustomPanelPage("Orders", "/orders"),
			pages.NewCustomPanelPage("Dashboard", "/"),
		}, http.StatusOK},
		"every page refused": {[]pages.IPanelItem{
			pages.NewCustomPanelPage("Orders", "/orders").Authorize(refusedPage),
		}, http.StatusNotFound},
		"no page": {nil, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			mux := http.NewServeMux()
			panel.New(mux).Path("ops").
				PanelMiddleware(middleware.Spa, middleware.ErrorPages).
				PanelItems(c.items...).
				RegisterRoutes()
			response := getHome(mux, nil)
			if response.StatusCode != c.status || response.Header.Get("Location") != "" {
				t.Errorf("GET /ops = %d to %q, want %d", response.StatusCode, response.Header.Get("Location"), c.status)
			}
		})
	}
}

// A guest at the root signs in first, on a login page that isn't sent
// anywhere itself, and is then shown the first page.
func TestAGuestAtAPanelsRootIsAskedToSignIn(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	defaults.RegisterDefaultViews()
	account := &homeUser{id: "7"}
	testauth.Use(t, account)
	mux := http.NewServeMux()
	panel.New(mux).Path("ops").
		PanelMiddleware(middleware.Spa, middleware.ErrorPages).
		AuthMiddleware(middleware.RequireUserAccount).
		StandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Login", "login",
			form.New[standaloneFeedback](nil).Schema(fields.NewInput[standaloneFeedback]("Message")))).
		PanelItems(pages.NewCustomPanelPage("Orders", "/orders")).
		RegisterRoutes()

	response := getHome(mux, nil)
	login := response.Header.Get("Location")
	if !strings.HasPrefix(login, "/ops/login") {
		t.Fatalf("a guest's GET /ops = %d to %q, want the login page", response.StatusCode, login)
	}
	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, login, nil))
	if page.Code != http.StatusOK {
		t.Errorf("the login page answers a guest %d to %q, want 200", page.Code, page.Header().Get("Location"))
	}
	response = getHome(mux, nil, testauth.SessionCookie(t, account))
	if got := response.Header.Get("Location"); got != "/ops/orders" {
		t.Errorf("a signed-in GET /ops = %d to %q, want /ops/orders", response.StatusCode, got)
	}
}
