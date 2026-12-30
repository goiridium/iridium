package formworkflows_test

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/network/wrapper"
)

type searchTicket struct {
	ID    uint
	Title string
	Owner string
}

var renderedSearchURL = regexp.MustCompile(`hx-post="([^"]*/form/search[^"]*)"`)

type ownerSearch = func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error)

// searchTicketMux mounts an edit form whose Owner select searches remotely and
// is hidden from every role but manager, with the field routes a page adds.
func searchTicketMux(t *testing.T, search ownerSearch) *http.ServeMux {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[searchTicket]()
	defaults.RegisterDefaultViews()

	rows := []searchTicket{{ID: 1, Title: "printer jam"}}
	owner := fields.NewSelect[searchTicket]("Owner").
		Searchable().
		SearchResultsUsing(search).
		HiddenFn(func(ctx *ctxform.Field[searchTicket]) (bool, error) {
			return ctx.Request.Header.Get("X-Role") != "manager", nil
		})
	definition := form.New[searchTicket](slicedriver.New(&rows, nil)).ID("tickets").Operation("edit").Schema(
		fields.NewInput[searchTicket]("Title"),
		owner,
	)
	resolved := form.NewFormResolvable("tickets/{id}", definition)
	mux := http.NewServeMux()
	general := wrapper.NewGeneralMux(mux)
	form.RegisterRoutes(resolved, general)
	traits.NewActionable().PrefixedSubActionable("/tickets/{id}", resolved.GetActionable()).Execute(general)
	return mux
}

// openTicketForm gets the edit form as role: its page, checkpoint and cookies.
func openTicketForm(t *testing.T, mux *http.ServeMux, role string) (body, token string, cookies []*http.Cookie) {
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
	return body, html.UnescapeString(match[1] + match[2]), recorder.Result().Cookies()
}

func searchAs(ctx context.Context, mux *http.ServeMux, role, target string, body url.Values, cookies []*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(body.Encode()))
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
	mux := searchTicketMux(t, func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
		return []collections.Pair[string, string]{{Key: "u-7", Value: "dummy manager-only person"}}, nil
	})

	managerBody, managerToken, managerCookies := openTicketForm(t, mux, "manager")
	// Search where the form tells the browser to; a form that renders no
	// form search URL still has the select's own route.
	searchURL := "/tickets/1/actions/search/Owner"
	if urlMatch := renderedSearchURL.FindStringSubmatch(managerBody); urlMatch != nil {
		searchURL = html.UnescapeString(urlMatch[1])
	}

	t.Run("manager can search", func(t *testing.T) {
		got := searchAs(t.Context(), mux, "manager", searchURL, url.Values{"q": {"dummy"}, form.StateFieldName: {managerToken}}, managerCookies)
		if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `data-option-key="u-7"`) {
			t.Fatalf("manager search answered %d without the option: %s", got.Code, got.Body.String())
		}
	})

	t.Run("clerk is refused", func(t *testing.T) {
		clerkBody, clerkToken, clerkCookies := openTicketForm(t, mux, "clerk")
		if strings.Contains(clerkBody, "dummy manager-only person") {
			t.Fatal("the clerk's form rendered the hidden select")
		}
		got := searchAs(t.Context(), mux, "clerk", searchURL, url.Values{"q": {"dummy"}, form.StateFieldName: {clerkToken}}, clerkCookies)
		if got.Code < 400 || strings.Contains(got.Body.String(), "u-7") {
			t.Fatalf("the clerk's search of a select hidden from them answered %d: %s", got.Code, got.Body.String())
		}
	})

	t.Run("field route no longer answers", func(t *testing.T) {
		got := searchAs(t.Context(), mux, "clerk", "/tickets/1/actions/search/Owner", url.Values{"q": {"dummy"}}, nil)
		if got.Code != http.StatusNotFound || strings.Contains(got.Body.String(), "u-7") {
			t.Fatalf("the select's own search route answered %d for a select in a form: %s", got.Code, got.Body.String())
		}
	})
}

// errorLines keeps what is logged as an error.
type errorLines struct {
	logger.StdLogger
	lines []string
}

func (l *errorLines) Error(msg string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(msg, args...))
}

// A search whose callback failed was logged where the callback ran and again
// where the request was answered. The first line came as an error whatever the
// callback returned, also for a search the browser had dropped for the next
// letter typed.
func TestAFailedRemoteSearchIsLoggedOnce(t *testing.T) {
	down := errors.New("the directory is down")
	ctx, dropRequest := context.WithCancel(t.Context())
	mux := searchTicketMux(t, func(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
		if ctx.Search == "dropped" {
			dropRequest()
			return nil, ctx.Request.Context().Err()
		}
		return nil, down
	})
	body, token, cookies := openTicketForm(t, mux, "manager")
	searchURL := html.UnescapeString(renderedSearchURL.FindStringSubmatch(body)[1])

	log, previous := &errorLines{}, logger.Log
	logger.SetLogger(log)
	t.Cleanup(func() { logger.SetLogger(previous) })

	got := searchAs(ctx, mux, "manager", searchURL, url.Values{"q": {"ada"}, form.StateFieldName: {token}}, cookies)
	if got.Code != http.StatusInternalServerError || len(log.lines) != 1 || !strings.Contains(log.lines[0], down.Error()) {
		t.Errorf("a failed search answered %d and logged %q, want 500 and one line with its error", got.Code, log.lines)
	}

	log.lines = nil
	searchAs(ctx, mux, "manager", searchURL, url.Values{"q": {"dropped"}, form.StateFieldName: {token}}, cookies)
	if ctx.Err() == nil || len(log.lines) != 0 {
		t.Errorf("a search the browser dropped logged %q as errors", log.lines)
	}
}
