package formworkflows_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type searchTicket struct {
	ID    uint
	Title string
	Owner string
}

var renderedSearchURL = regexp.MustCompile(`hx-post="([^"]*/form/search[^"]*)"`)

// searchTicketMux mounts an edit form whose Owner select searches remotely and
// is hidden from every role but manager, with the field routes a page adds.
func searchTicketMux(t *testing.T) *http.ServeMux {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[searchTicket]()
	defaults.RegisterDefaultViews()

	rows := []searchTicket{{ID: 1, Title: "printer jam"}}
	owner := components.NewSelectResolvable[searchTicket, string]("Owner").
		Searchable().
		SearchResultsUsing(func(ctx *ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
			return []collections.Pair[string, string]{{Key: "u-7", Value: "dummy manager-only person"}}, nil
		}).
		HiddenFn(func(ctx *ctxForm.Field[searchTicket]) bool {
			return ctx.Request.Header.Get("X-Role") != "manager"
		})
	definition := form.NewForm[searchTicket](slicedriver.NewSliceDriver(&rows, nil)).FEID("tickets").Operation("edit").Schema(
		components.NewInputResolvable[searchTicket, string]("Title"),
		owner,
	)
	resolved := form.NewFormResolvable("tickets/{id}", definition)
	mux := http.NewServeMux()
	general := wrapper.NewGeneralMux(mux)
	form.RegisterRoutes(resolved, general)
	traits.NewActionable().PrefixedSubActionable("/tickets/{id}", resolved.GetActionable()).Execute(general)
	return mux
}

func searchAs(mux *http.ServeMux, role, target string, body url.Values, cookies []*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("X-Role", role)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	return recorder
}

// The search route of a select ran SearchResultsUsing for anyone who could
// open the page, so a select hidden from a user (HiddenFn) still returned its
// options to them. A select in a form now searches through the form, which
// opens the request's checkpoint and refuses a field the requester can't see.
func TestRemoteSearchAnswersOnlyARequesterWhoCanSeeTheSelect(t *testing.T) {
	mux := searchTicketMux(t)

	fill := func(role string) (body string, token string, cookies []*http.Cookie) {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/tickets/1/form", nil)
		request.Header.Set("X-Role", role)
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("form for %s answered %d", role, recorder.Code)
		}
		body = recorder.Body.String()
		match := renderedStateToken.FindStringSubmatch(body)
		if match == nil {
			t.Fatalf("form for %s rendered no checkpoint", role)
		}
		token = html.UnescapeString(match[1] + match[2])
		return body, token, recorder.Result().Cookies()
	}

	managerBody, managerToken, managerCookies := fill("manager")
	// Search where the form tells the browser to; a form that renders no
	// form search URL still has the select's own route.
	searchURL := "/tickets/1/actions/search/Owner"
	if urlMatch := renderedSearchURL.FindStringSubmatch(managerBody); urlMatch != nil {
		searchURL = html.UnescapeString(urlMatch[1])
	}

	t.Run("manager can search", func(t *testing.T) {
		got := searchAs(mux, "manager", searchURL, url.Values{"q": {"dummy"}, form.StateFieldName: {managerToken}}, managerCookies)
		if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `data-option-key="u-7"`) {
			t.Fatalf("manager search answered %d without the option: %s", got.Code, got.Body.String())
		}
	})

	t.Run("clerk is refused", func(t *testing.T) {
		clerkBody, clerkToken, clerkCookies := fill("clerk")
		if strings.Contains(clerkBody, "dummy manager-only person") {
			t.Fatal("the clerk's form rendered the hidden select")
		}
		got := searchAs(mux, "clerk", searchURL, url.Values{"q": {"dummy"}, form.StateFieldName: {clerkToken}}, clerkCookies)
		if got.Code < 400 || strings.Contains(got.Body.String(), "u-7") {
			t.Fatalf("the clerk's search of a select hidden from them answered %d: %s", got.Code, got.Body.String())
		}
	})

	t.Run("field route no longer answers", func(t *testing.T) {
		got := searchAs(mux, "clerk", "/tickets/1/actions/search/Owner", url.Values{"q": {"dummy"}}, nil)
		if got.Code != http.StatusNotFound || strings.Contains(got.Body.String(), "u-7") {
			t.Fatalf("the select's own search route answered %d for a select in a form: %s", got.Code, got.Body.String())
		}
	})
}
