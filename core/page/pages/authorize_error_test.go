package pages_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
)

var errRolesOffline = errors.New("roles store offline")

// brokenCheck fails, and says it allows: a request it fails must still never
// be let through.
func brokenCheck(*ctxpanel.PanelPage) (auth.Response, error) {
	return auth.Allow(), errRolesOffline
}

// An Authorize check that could fail (one that reads the user's roles from
// the database) could only allow or deny, so a store that was down denied
// with 403, or allowed. It returns an error, which fails the request as any
// builder callback's does: the page answers with the error, never with
// itself, whatever the Response says.
func TestAFailingAuthorizeCheckFailsThePagesRequest(t *testing.T) {
	batch.RegisterUserType[accessRecord]()
	rows := []accessRecord{{ID: 1, Name: "Ada"}}
	records := slicedriver.New(&rows, nil)
	brokenRecordCheck := func(*ctxpanel.PanelPageRecord[accessRecord]) (auth.Response, error) {
		return auth.Allow(), errRolesOffline
	}

	for name, test := range map[string]struct {
		page   routedPage
		target string
	}{
		"custom": {pages.NewCustomPanelPage("Reports", "/reports").Authorize(brokenCheck), "/reports"},
		"panel form": {pages.NewPanelFormPage("Settings", "/settings", form.New[accessRecord](records)).
			Authorize(brokenCheck), "/settings"},
		"panel table": {pages.NewPanelTablePage("People", "/people", table.New[accessRecord](records)).
			Authorize(brokenCheck), "/people"},
		"record": {pages.NewPanelFormRecordPage("Edit", "/{id}/edit", form.New[accessRecord](records)).
			Authorize(brokenRecordCheck), "/1/edit"},
		"form": {pages.NewStandaloneFormPage("Plain form", "/plain-form", form.New[accessRecord](records)).
			Authorize(brokenCheck), "/plain-form"},
		"table": {pages.NewStandaloneTablePage("Plain table", "/plain-table", table.New[accessRecord](records)).
			Authorize(brokenCheck), "/plain-table"},
	} {
		t.Run(name, func(t *testing.T) {
			response, panicked := serveRoutes(t, test.page, http.MethodGet, test.target)
			if panicked != nil {
				t.Fatalf("request panicked: %v", panicked)
			}
			if response.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500 for the check's error", response.Code)
			}
		})
	}
}

// A group's check guards every page beneath it: one that fails fails the
// request for each, before the page's own check.
func TestAFailingGroupCheckFailsItsPagesRequests(t *testing.T) {
	pageChecked := false
	group := pages.NewPanelNavGroup("Reports").Authorize(brokenCheck).Children(
		pages.NewCustomPanelPage("Totals", "/totals").Authorize(func(*ctxpanel.PanelPage) (auth.Response, error) {
			pageChecked = true
			return auth.Allow(), nil
		}),
	)
	if got := serveGroup(t, group, "/reports/totals")["/reports/totals"]; got != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", got)
	}
	if pageChecked {
		t.Error("the page's check ran after its group's failed")
	}
}

// In the sidebar, a check that fails locks its entry (it never shows as
// allowed) and fails the request that renders it, as a NavHiddenFn's error
// does: the page or the sidebar's refresh answers with the error.
func TestAFailingCheckLocksItsSidebarEntryAndFailsTheRender(t *testing.T) {
	pages.RegisterNavResolvers()
	page := pages.NewCustomPanelPage("Payroll", "/payroll").Authorize(brokenCheck)
	page.CompileRoute("")
	request := callbackerr.Request(httptest.NewRequest(http.MethodGet, "/admin", nil))
	ctx := ctxpanel.NewPanelPageContext(request, httptest.NewRecorder())

	if access := page.NavigationAccess.Get(ctx); access.Allowed {
		t.Error("the entry of a check that failed is allowed")
	}
	_ = navigation.NewNavLink("/admin", page, ctx)
	err := callbackerr.Err(request.Context())
	if !errors.Is(err, errRolesOffline) || !strings.Contains(err.Error(), "Authorize") {
		t.Fatalf("the request's error = %v, want the check's, named for Authorize", err)
	}
}

// AllowWhen's check can't fail: it never returns an error.
func TestAllowWhenNeverFails(t *testing.T) {
	check := auth.AllowWhen(func(*ctxpanel.PanelPage) bool { return false })
	if access, err := check(nil); err != nil || access.Allowed {
		t.Fatalf("AllowWhen(false) = (%v, %v), want a denial and no error", access, err)
	}
}
