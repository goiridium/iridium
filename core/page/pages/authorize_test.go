package pages_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
)

// A page's access check could only say yes or no, and no was always 403, so
// a page whose existence is itself private (another tenant's report, a
// record the user may not know of) said it was there. Authorize answers as
// the check says: 404 for what the user mustn't know exists, another client
// error, and the check's own message.
func TestAuthorizeAnswersWithTheChecksDenial(t *testing.T) {
	batch.RegisterUserType[accessRecord]()
	rows := []accessRecord{{ID: 1, Name: "Ada"}, {ID: 2, Name: "Grace"}}
	records := slicedriver.New(&rows, nil)
	notFound := func(*ctxpanel.PanelPage) (auth.Response, error) { return auth.DenyAsNotFound(), nil }
	upgrade := func(*ctxpanel.PanelPage) (auth.Response, error) {
		return auth.DenyWithStatus(http.StatusPaymentRequired, "Upgrade to see this"), nil
	}
	// Ada's record is someone else's: it is not found. Grace's is shown.
	notAda := func(ctx *ctxpanel.PanelPageRecord[accessRecord]) (auth.Response, error) {
		if ctx.Model.Name == "Ada" {
			return auth.DenyAsNotFound(), nil
		}
		return auth.Allow(), nil
	}

	tests := map[string]struct {
		page   routedPage
		target string
		status int
		body   string
	}{
		"custom, not found": {pages.NewCustomPanelPage("Reports", "/reports").Authorize(notFound),
			"/reports", http.StatusNotFound, "Page not found"},
		"panel table, with a status and message": {pages.NewPanelTablePage("People", "/people", table.New[accessRecord](records)).
			Authorize(upgrade), "/people", http.StatusPaymentRequired, "Upgrade to see this"},
		"panel form, a 403 with a message": {pages.NewPanelFormPage("Settings", "/settings", form.New[accessRecord](records)).
			Authorize(func(*ctxpanel.PanelPage) (auth.Response, error) { return auth.Deny("Only owners change settings"), nil }),
			"/settings", http.StatusForbidden, "Only owners change settings"},
		"record, someone else's": {pages.NewPanelFormRecordPage("Edit", "/{id}/edit", form.New[accessRecord](records)).
			Authorize(notAda), "/1/edit", http.StatusNotFound, "Page not found"},
		"form": {pages.NewStandaloneFormPage("Plain form", "/plain-form", form.New[accessRecord](records)).
			Authorize(notFound), "/plain-form", http.StatusNotFound, "Page not found"},
		"table": {pages.NewStandaloneTablePage("Plain table", "/plain-table", table.New[accessRecord](records)).
			Authorize(upgrade), "/plain-table", http.StatusPaymentRequired, "Upgrade to see this"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			response, panicked := serveRoutes(t, test.page, http.MethodGet, test.target)
			if panicked != nil {
				t.Fatalf("request panicked: %v", panicked)
			}
			if response.Code != test.status || strings.TrimSpace(response.Body.String()) != test.body {
				t.Fatalf("answered %d %q, want %d %q", response.Code, response.Body.String(), test.status, test.body)
			}
		})
	}

	page := pages.NewPanelFormRecordPage("Edit", "/{id}/edit", form.New[accessRecord](records)).Authorize(notAda)
	reached := false
	handler := page.AuthMiddlewareArr[0](http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	request := httptest.NewRequest(http.MethodGet, "/2/edit", nil)
	request.SetPathValue("id", "2")
	handler.ServeHTTP(httptest.NewRecorder(), request)
	if !reached {
		t.Fatal("the record the check allows was refused")
	}
}

// A group's or resource's denial is the answer for every page beneath it,
// and the first check that denies gives it.
func TestAuthorizeOnAGroupAnswersForItsPages(t *testing.T) {
	group := pages.NewPanelNavGroup("Reports").
		Authorize(func(*ctxpanel.PanelPage) (auth.Response, error) { return auth.DenyAsNotFound(), nil }).
		Authorize(auth.AllowWhen(allowIf(false))).
		Children(pages.NewCustomPanelPage("Totals", "/totals"))
	if got := serveGroup(t, group, "/reports/totals")["/reports/totals"]; got != http.StatusNotFound {
		t.Fatalf("a page of a group denied as not found: status %d, want 404", got)
	}
}

// The sidebar and the page tabs leave out a page denied as not found even
// where denied pages are shown greyed out, and lock one denied otherwise.
func TestAuthorizeLocksTheNavigation(t *testing.T) {
	pages.RegisterNavResolvers()
	ctx := ctxpanel.NewPanelPageContext(httptest.NewRequest(http.MethodGet, "/admin", nil), httptest.NewRecorder())

	hidden := pages.NewCustomPanelPage("Audit", "/audit").NavShowDenied().
		Authorize(func(*ctxpanel.PanelPage) (auth.Response, error) { return auth.DenyAsNotFound(), nil })
	if nav := hidden.ResolveNavElement(ctx); !nav.Locked || nav.Visible {
		t.Fatalf("denied as not found: locked %v, visible %v; want locked and left out", nav.Locked, nav.Visible)
	}
	shown := pages.NewCustomPanelPage("Billing", "/billing").NavShowDenied().
		Authorize(func(*ctxpanel.PanelPage) (auth.Response, error) { return auth.Deny("Owners only"), nil })
	if nav := shown.ResolveNavElement(ctx); !nav.Locked || !nav.Visible {
		t.Fatalf("denied: locked %v, visible %v; want locked and shown greyed out", nav.Locked, nav.Visible)
	}
}
