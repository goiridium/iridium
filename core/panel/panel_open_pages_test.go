package panel_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/middleware"
)

// Who asks, named by the request's X-User.
const (
	guest    = ""
	employee = "employee"
	outsider = "outsider" // signed in, but the panel refuses them
)

type account string

func (a account) GetID() string { return string(a) }

// headerGuard signs in the user a request names, and counts the sessions it
// renews.
type headerGuard struct{ renewed *int }

func (headerGuard) User(r *http.Request) (user.IUser, error) {
	if name := r.Header.Get("X-User"); name != guest {
		return account(name), nil
	}
	return nil, nil
}
func (headerGuard) LoginURL(_ *http.Request, panelPath, _ string) string { return panelPath + "/login" }
func (headerGuard) Logout(http.ResponseWriter, *http.Request, string) (string, error) {
	return "/", nil
}
func (g headerGuard) Refresh(http.ResponseWriter, *http.Request) { *g.renewed++ }

type inboxOfTwo struct{ notification.PersistedCentre }

func (inboxOfTwo) UnreadCount(context.Context, string) (int64, error) { return 2, nil }

func withHeaderGuard(t *testing.T) (renewed *int) {
	t.Helper()
	defaults.RegisterDefaultViews()
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())
	renewed = new(int)
	apptest.Config().Guard = headerGuard{renewed}
	return renewed
}

func pageAs(mux http.Handler, path, who string, headers ...string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("X-User", who)
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// Around a page that skips the sign-in, the sidebar, the page's tabs and the
// panel's own buttons led a guest to pages and actions that need it, and named
// them. Only what is open to a guest is there now. Who the panel lets in sees
// what they see around any other page.
func TestAnOpenPageShowsAGuestOnlyWhatIsOpen(t *testing.T) {
	renewed := withHeaderGuard(t)
	checked := 0
	employees := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			checked++
			if r.Header.Get("X-User") != employee {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	refuse := auth.AllowWhen(func(*ctxpanel.PanelPage) bool { return false })
	nothing := func(*ctxaction.Action) error { return nil }

	mux := http.NewServeMux()
	panel.New(mux).ID("admin").Path("admin").
		PanelMiddleware(middleware.Spa).
		AuthMiddleware(middleware.RequireUserAccount, employees).
		PersistedNotifications(inboxOfTwo{}).
		NavTopCallback(nothing).
		HeaderActions(
			panel.NewHeaderAction("sync").Label("Sync now").Callback(nothing),
			panel.NewHeaderAction("manual").Label("Read the manual").URL("/manual"),
		).
		UserMenu(panel.NewUserMenu().Actions(
			panel.NewMenuAction("leave").Label("Sign me out").Callback(func(*ctxpanel.PanelMenu) error { return nil }),
			panel.NewMenuAction("contact").Label("Contact").URL("/contact"),
		)).
		PanelItems(
			pages.NewCustomPanelPage("Status", "/status").SkipAuth().SubPages(
				pages.NewCustomPanelPage("Uptime", "/uptime").SkipAuth(),
				pages.NewCustomPanelPage("Incidents", "/incidents"),
			),
			pages.NewCustomPanelPage("Reports", "/reports"),
			pages.NewCustomPanelPage("Payroll", "/payroll").Authorize(refuse).NavShowDenied(),
			pages.NewCustomPanelPage("Handbook", "/handbook").SubPages(
				pages.NewCustomPanelPage("Welcome", "/welcome").SkipAuth(),
			),
			pages.NewPanelNavGroup("Settings").Children(
				pages.NewPanelNavGroup("Security").Children(pages.NewCustomPanelPage("Keys", "/keys")),
				pages.NewPanelNavGroup("About").Children(pages.NewCustomPanelPage("Licence", "/licence").SkipAuth()),
			),
			resource.New[struct{}]("Invoices").Pages(
				pages.NewCustomPanelPage("Open invoices", "/open"),
				pages.NewCustomPanelPage("Rates", "/rates").SkipAuth(),
			),
			pages.NewPanelNavLink("Website", "https://example.com/").FullURL(),
		).
		RegisterRoutes()

	link := func(path string) string { return `href="/admin` + path + `"` }
	parts := []struct {
		part string
		open bool
	}{
		{link("/status"), true},
		{link("/status/uptime"), true},
		{link("/status/incidents"), false},
		{link("/reports"), false},
		{"Payroll", false},
		{link("/handbook"), false},
		{"Handbook", true}, // as a heading
		{link("/handbook/welcome"), true},
		{"Settings", true},
		{"Security", false},
		{link("/settings/security/keys"), false},
		{link("/settings/about/licence"), true},
		{link("/invoices/open"), false},
		{link("/invoices/rates"), true},
		{`href="https://example.com/"`, true},
		{"/admin/header-actions/nav-top", false},
		{"Sync now", false},
		{"Read the manual", true},
		{"Sign me out", false},
		{"Contact", true},
		{"/admin/ir/notifications", false},
	}
	for _, path := range []string{"/admin/status", "/admin/settings/about/licence"} {
		for _, who := range []string{guest, outsider, employee} {
			*renewed, checked = 0, 0
			response := pageAs(mux, path, who)
			body := response.Body.String()
			if response.Code != http.StatusOK || !strings.Contains(body, "data-sidebar") {
				t.Fatalf("GET %s as %q: status %d; want the page with the sidebar", path, who, response.Code)
			}
			for _, tc := range parts {
				if shown, want := strings.Contains(body, tc.part), tc.open || who == employee; shown != want {
					t.Errorf("GET %s as %q: shows %q = %t, want %t", path, who, tc.part, shown, want)
				}
			}
			if *renewed != 0 {
				t.Errorf("GET %s as %q renewed a session, whose cookie was dropped", path, who)
			}
			if who != guest && checked != 1 {
				t.Errorf("GET %s as %q asked the panel's check %d times, want once", path, who, checked)
			}
		}
	}

	checked = 0
	if response := pageAs(mux, "/admin/reports", employee); response.Code != http.StatusOK || checked != 1 {
		t.Errorf("a page behind the sign-in: status %d, its check ran %d times; want 200 and once", response.Code, checked)
	}
	// A navigation within the panel replaces the page alone, its tabs included.
	response := pageAs(mux, "/admin/status", guest, "HX-Request", "true", "HX-Target", "#content")
	if body := response.Body.String(); !strings.Contains(body, link("/status/uptime")) || strings.Contains(body, link("/status/incidents")) {
		t.Errorf("the tabs for a guest: want Uptime and not Incidents, got %s", body)
	}
}

// The sign-in lets a guest through to the login page by its address, so what
// is around it follows the same rule whether it calls SkipAuth or not, and
// wherever the panel lists the sign-in.
func TestALoginPageInThePanelShowsAGuestOnlyWhatIsOpen(t *testing.T) {
	withHeaderGuard(t)
	for name, signIn := range map[string]func(*panel.Panel){
		"in AuthMiddleware": func(p *panel.Panel) {
			p.PanelMiddleware(middleware.Spa).AuthMiddleware(middleware.RequireUserAccount)
		},
		"in PanelMiddleware": func(p *panel.Panel) {
			p.PanelMiddleware(middleware.Spa, middleware.RequireUserAccount)
		},
		"in Middleware": func(p *panel.Panel) {
			p.Middleware(middleware.RequireUserAccount).PanelMiddleware(middleware.Spa)
		},
	} {
		for _, skips := range []bool{true, false} {
			mux := http.NewServeMux()
			p := panel.New(mux).ID("admin").Path("admin").
				UserMenu(panel.NewUserMenu().Label("Your account").Actions(
					panel.NewMenuAction("leave").Callback(func(*ctxpanel.PanelMenu) error { return nil }),
				)).
				PanelItems(
					pages.NewCustomPanelPage("Sign in", "/login").SkipAuth(skips),
					pages.NewCustomPanelPage("Reports", "/reports"),
				)
			signIn(p)
			p.RegisterRoutes()

			for _, who := range []string{guest, employee} {
				response := pageAs(mux, "/admin/login", who)
				body := response.Body.String()
				if response.Code != http.StatusOK || !strings.Contains(body, `href="/admin/login"`) {
					t.Fatalf("%s, SkipAuth %t, as %q: status %d; want the login page in the sidebar", name, skips, who, response.Code)
				}
				for _, part := range []string{`href="/admin/reports"`, "Your account"} {
					if shown := strings.Contains(body, part); shown != (who == employee) {
						t.Errorf("%s, SkipAuth %t, as %q: shows %q = %t", name, skips, who, part, shown)
					}
				}
			}
		}
	}
}
