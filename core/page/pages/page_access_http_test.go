package pages_test

import (
	stdcontext "context"
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/network/wrapper"
)

type accessRecord struct {
	ID   uint
	Name string
}

type routedPage interface {
	RegisterRoutes(wrapper.IMux)
}

// serveRoutes registers page (compiling its route first when it is a panel
// page) and serves one request.
func serveRoutes(t *testing.T, page routedPage, method, target string) (*httptest.ResponseRecorder, any) {
	t.Helper()
	defaults.RegisterDefaultViews()
	if compilable, ok := page.(interface{ CompileRoute(string) }); ok {
		compilable.CompileRoute("")
	}
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	response := httptest.NewRecorder()
	var panicked any
	func() {
		defer func() { panicked = recover() }()
		mux.ServeHTTP(response, httptest.NewRequest(method, target, nil))
	}()
	return response, panicked
}

func deniedPages() map[string]struct {
	page   routedPage
	target string
} {
	batch.RegisterUserType[accessRecord]()
	rows := []accessRecord{{ID: 1, Name: "Ada"}}
	records := slicedriver.New(&rows, nil)
	deny := func(*ctxpanel.PanelPage) bool { return false }

	return map[string]struct {
		page   routedPage
		target string
	}{
		"custom": {pages.NewCustomPanelPage("Reports", "/reports").Authorize(auth.AllowWhen(deny)), "/reports"},
		"panel form": {pages.NewPanelFormPage("Settings", "/settings", form.New[accessRecord](records)).
			Authorize(auth.AllowWhen(deny)), "/settings"},
		"panel table": {pages.NewPanelTablePage("People", "/people", table.New[accessRecord](records)).
			Authorize(auth.AllowWhen(deny)), "/people"},
		"record": {pages.NewPanelFormRecordPage("Edit", "/{id}/edit", form.New[accessRecord](records)).
			Authorize(auth.AllowWhen(func(*ctxpanel.PanelPageRecord[accessRecord]) bool { return false })), "/1/edit"},
		"form": {pages.NewStandaloneFormPage("Plain form", "/plain-form", form.New[accessRecord](records)).
			Authorize(auth.AllowWhen(deny)), "/plain-form"},
		// The same check guards a plain table page: its Authorize took a
		// *context.Context, unlike every other page's.
		"table": {pages.NewStandaloneTablePage("Plain table", "/plain-table", table.New[accessRecord](records)).
			Authorize(auth.AllowWhen(deny)), "/plain-table"},
		"the records a table's Select all takes": {pages.NewPanelTablePage("Members", "/members", table.New[accessRecord](records).ClickToSelect()).
			Authorize(auth.AllowWhen(deny)), "/members/table/selection"},
	}
}

// A denied page answered with http.Redirect(w, r, "/", 403): a 403 carrying a
// Location header and an untranslated "Forbidden" link instead of the
// framework's access-denied error that actions and other denials use.
func TestDeniedPagesAnswerWithTheForbiddenError(t *testing.T) {
	for name, test := range deniedPages() {
		t.Run(name, func(t *testing.T) {
			response, panicked := serveRoutes(t, test.page, http.MethodGet, test.target)
			if panicked != nil {
				t.Fatalf("request panicked: %v", panicked)
			}
			if response.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
			}
			if location := response.Header().Get("Location"); location != "" {
				t.Fatalf("a denial must not carry a Location header, got %q", location)
			}
			if body := response.Body.String(); !strings.Contains(body, "Access denied") {
				t.Fatalf("body = %q, want the translated access-denied error", body)
			}
		})
	}
}

type teamKey struct{}

// A page's own middleware wraps its access check on the page route, so a
// check can rely on what the middleware loaded (here the team from the
// route). The page's sub-routes (widgets, forms, tables, actions, custom
// routes, child pages) ran the check before that middleware, so they were
// denied while the page itself rendered.
func TestPageSubRoutesRunPageMiddlewareBeforeTheAccessCheck(t *testing.T) {
	defaults.RegisterDefaultViews()
	loadTeam := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(stdcontext.WithValue(r.Context(), teamKey{}, "platform")))
		})
	}
	page := pages.NewCustomPanelPage("Team", "/team").
		Middleware(loadTeam).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool {
			return ctx.Request.Context().Value(teamKey{}) == "platform"
		})).
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("/members", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
		})
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	for target, want := range map[string]int{"/team": http.StatusOK, "/team/members": http.StatusNoContent} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != want {
			t.Errorf("%s: status = %d, want %d", target, response.Code, want)
		}
	}
}

type tenantKey struct{}

// Page middleware runs first listed first on every route of the page. The
// page's own route ran its list backwards while the routes beneath it ran it
// forwards, so two middlewares that depend on each other (load the tenant,
// then require it) failed on one of them whichever order they were listed in.
func TestPageMiddlewareRunsInListedOrderOnEveryRoute(t *testing.T) {
	defaults.RegisterDefaultViews()
	loadTenant := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(stdcontext.WithValue(r.Context(), tenantKey{}, "acme")))
		})
	}
	requireTenant := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Context().Value(tenantKey{}) == nil {
				http.Error(w, "no tenant", http.StatusTeapot)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	page := pages.NewCustomPanelPage("Billing", "/billing").
		Middleware(loadTenant, requireTenant).
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("/invoices", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
		})
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	for target, want := range map[string]int{"/billing": http.StatusOK, "/billing/invoices": http.StatusNoContent} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != want {
			t.Errorf("%s: status = %d, want %d", target, response.Code, want)
		}
	}
}

func requestHas(header string) func(*ctxpanel.PanelPage) bool {
	return func(ctx *ctxpanel.PanelPage) bool { return ctx.Request.Header.Get(header) == "yes" }
}

// Calling Authorize twice kept only the last check: a page gated to
// administrators by a shared helper and then to editors let every editor in.
func TestCanAccessCalledTwiceRequiresBothChecks(t *testing.T) {
	defaults.RegisterDefaultViews()
	page := pages.NewCustomPanelPage("Payroll", "/payroll").
		Authorize(auth.AllowWhen(requestHas("X-Admin"))).
		Authorize(auth.AllowWhen(requestHas("X-Editor")))
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	for _, test := range []struct {
		headers []string
		want    int
	}{
		{headers: []string{"X-Editor"}, want: http.StatusForbidden},
		{headers: []string{"X-Admin"}, want: http.StatusForbidden},
		{headers: []string{"X-Admin", "X-Editor"}, want: http.StatusOK},
	} {
		request := httptest.NewRequest(http.MethodGet, "/payroll", nil)
		for _, header := range test.headers {
			request.Header.Set(header, "yes")
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != test.want {
			t.Errorf("headers %v: status = %d, want %d", test.headers, response.Code, test.want)
		}

		locked := page.ResolveNavElement(ctxpanel.NewPanelPageContext(request, httptest.NewRecorder())).Locked
		if wantLocked := test.want != http.StatusOK; locked != wantLocked {
			t.Errorf("headers %v: sidebar locked = %v, want %v", test.headers, locked, wantLocked)
		}
	}
}
