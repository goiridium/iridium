package middleware

import (
	"bufio"
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/gorilla/sessions"
)

// The CLI scaffold lists ErrorPages in the panel's root middleware, which
// wraps the SSE stream too. Live notifications must still connect there.
func TestScaffoldPanelMiddlewareStreamsSSE(t *testing.T) {
	previousConfig, previousStore, previousBroker := apptest.Config(), auth.Store, sse.GlobalBroker
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
		auth.Store, sse.GlobalBroker = previousStore, previousBroker
	})
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	sse.GlobalBroker = nil
	viewdefaults.RegisterDefaultViews()

	mux := http.NewServeMux()
	panel.New(mux).
		ID("admin").
		Path("admin").
		Middleware(Compression, Spa, ErrorPages).
		AuthMiddleware().
		RegisterRoutes()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	request, _ := http.NewRequest(http.MethodGet, server.URL+"/admin"+routes.SSERoute, nil)
	request.Header.Set("Accept", "text/event-stream")
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("SSE handshake: status %d, Content-Type %q; want 200 text/event-stream", response.StatusCode, response.Header.Get("Content-Type"))
	}
	lines := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(response.Body).ReadString('\n')
		lines <- line
	}()
	select {
	case line := <-lines:
		if !strings.HasPrefix(line, ": connection established") {
			t.Fatalf("first stream line %q, want the connection preamble", line)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the stream's first event did not arrive while the connection was open")
	}
}

// A successful response goes out as it is written instead of being held
// until the handler returns.
func TestErrorPagesWritesSuccessfulResponsesThrough(t *testing.T) {
	recorder := httptest.NewRecorder()
	ErrorPages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write([]byte("chunk one"))
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("the handler behind ErrorPages cannot flush (an SSE stream answers 500 there)")
			return
		}
		flusher.Flush()
		if got := recorder.Body.String(); got != "chunk one" || !recorder.Flushed {
			t.Errorf("before the handler returned the client had %q (flushed %v)", got, recorder.Flushed)
		}
		_, _ = w.Write([]byte(", chunk two"))
	})).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/export", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "chunk one, chunk two" || recorder.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("status %d, body %q, Content-Type %q", recorder.Code, recorder.Body.String(), recorder.Header().Get("Content-Type"))
	}
}

// The error page replaces the body of an error, not the headers that go with
// it: a 405's Allow, a 503's Retry-After, a cookie the handler cleared.
func TestErrorPagesKeepsTheErrorsHeaders(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	for _, htmx := range []bool{false, true} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/admin/reports", nil)
		if htmx {
			request.Header.Set("HX-Request", "true")
		}
		ErrorPages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", "GET, HEAD")
			w.Header().Set("Retry-After", "120")
			w.Header().Set("Content-Disposition", `attachment; filename="report.csv"`)
			http.SetCookie(w, &http.Cookie{Name: "draft", Value: "", MaxAge: -1})
			w.WriteHeader(http.StatusMethodNotAllowed)
		})).ServeHTTP(recorder, request)

		if recorder.Code != http.StatusMethodNotAllowed {
			t.Fatalf("htmx=%v: status %d, want 405", htmx, recorder.Code)
		}
		if recorder.Header().Get("Allow") != "GET, HEAD" || recorder.Header().Get("Retry-After") != "120" || len(recorder.Result().Cookies()) != 1 {
			t.Errorf("htmx=%v: the error's headers were dropped: %v", htmx, recorder.Header())
		}
		if recorder.Header().Get("Content-Disposition") != "" {
			t.Errorf("htmx=%v: a header describing the replaced body was kept: %v", htmx, recorder.Header())
		}
	}
}

// An HTMX request's error is answered in its own response, where the client
// shows it as a toast in the tab that made the request, and not over SSE to
// every tab of the user. A client error keeps its translated message.
func TestErrorPagesAnswersHTMXErrorsInTheResponse(t *testing.T) {
	previousConfig, previousStore, previousBroker := apptest.Config(), auth.Store, sse.GlobalBroker
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
		auth.Store, sse.GlobalBroker = previousStore, previousBroker
	})
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	viewdefaults.RegisterDefaultViews()
	broker := sse.NewBroker()

	cases := []struct {
		name    string
		handler http.HandlerFunc
		status  int
		message string
	}{
		{"client error with its own message", func(w http.ResponseWriter, r *http.Request) {
			i18n.Error(r.Context(), w, "errors.form_state.change_refused", http.StatusConflict)
		}, http.StatusConflict, i18n.T("errors.form_state.change_refused")},
		{"client error without a body", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		}, http.StatusBadRequest, i18n.T("errors.page.bad_request_desc")},
		{"server error with internal detail", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "pq: relation \"users\" does not exist", http.StatusInternalServerError)
		}, http.StatusInternalServerError, i18n.T("errors.page.internal_desc")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/admin/cities/1/form/action", nil)
			request.Header.Set("HX-Request", "true")
			recorder := httptest.NewRecorder()
			ErrorPages(c.handler).ServeHTTP(recorder, request)

			if recorder.Code != c.status || recorder.Body.String() != c.message {
				t.Errorf("status %d, body %q; want %d with %q", recorder.Code, recorder.Body.String(), c.status, c.message)
			}
			if queued := len(broker.Notifier); queued != 0 {
				<-broker.Notifier
				t.Errorf("the error was also sent over SSE (%d message(s) queued for the user's tabs)", queued)
			}
		})
	}
}

func TestPanelMiddlewareHandlesUnmatchedRoutes(t *testing.T) {
	previousConfig, previousStore, previousBroker := apptest.Config(), auth.Store, sse.GlobalBroker
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
		auth.Store, sse.GlobalBroker = previousStore, previousBroker
	})
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32))
	sse.GlobalBroker = nil
	viewdefaults.RegisterDefaultViews()
	mux := http.NewServeMux()
	panel.New(mux).ID("admin").Path("admin").
		PanelMiddleware(Compression, Spa, ErrorPages).
		AuthMiddleware(RequireUserAccount).
		StandalonePages(pages.NewCustomPanelPage("existing", "existing").SkipAuth().CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /probe", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("existing route")) })
		})).RegisterRoutes()
	defer sse.GlobalBroker.Close()
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/admin/appointments/create", http.StatusNotFound},
		{http.MethodPost, "/admin/existing/probe", http.StatusMethodNotAllowed},
		{http.MethodGet, "/admin/existing/probe", http.StatusOK},
	} {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
		if recorder.Code != tc.status {
			t.Fatalf("%s %s = %d, want %d", tc.method, tc.path, recorder.Code, tc.status)
		}
		if tc.status == http.StatusNotFound && !strings.Contains(recorder.Body.String(), "<!doctype html>") {
			t.Errorf("unknown route did not render an error page: %s", recorder.Body.String())
		}
		if tc.status == http.StatusMethodNotAllowed && recorder.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("wrong method lost Allow header: %q", recorder.Header().Get("Allow"))
		}
		if tc.status == http.StatusOK && recorder.Body.String() != "existing route" {
			t.Errorf("registered route changed: %s", recorder.Body.String())
		}
	}
}

// An error page links back to the root of the panel that served it, or to
// the route the app gave ErrorPagesWithHome. Outside a panel, with no route,
// there is nowhere to send the user and the page has no link.
func TestErrorPagesLinkHome(t *testing.T) {
	previousConfig, previousStore, previousBroker := apptest.Config(), auth.Store, sse.GlobalBroker
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
		auth.Store, sse.GlobalBroker = previousStore, previousBroker
	})
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32))
	viewdefaults.RegisterDefaultViews()

	homeLink := func(body string) (string, bool) {
		at := strings.Index(body, "data-error-home-link")
		if at < 0 {
			return "", false
		}
		tag := body[strings.LastIndex(body[:at], "<a "):at]
		start := strings.Index(tag, `href="`) + len(`href="`)
		return tag[start : start+strings.Index(tag[start:], `"`)], true
	}

	for _, tc := range []struct {
		name, panelPath string
		errorPages      func(http.Handler) http.Handler
		path, want      string
	}{
		{"panel root", "admin", ErrorPages, "/admin/missing", "/admin"},
		{"custom route", "admin", ErrorPagesWithHome("/admin/orders"), "/admin/missing", "/admin/orders"},
		{"empty route keeps the panel root", "admin", ErrorPagesWithHome(""), "/admin/missing", "/admin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sse.GlobalBroker = nil
			mux := http.NewServeMux()
			panel.New(mux).ID("admin").Path(tc.panelPath).
				PanelMiddleware(Compression, Spa, tc.errorPages).
				RegisterRoutes()
			defer sse.GlobalBroker.Close()

			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if recorder.Code != http.StatusNotFound {
				t.Fatalf("GET %s = %d, want 404", tc.path, recorder.Code)
			}
			got, ok := homeLink(recorder.Body.String())
			if !ok || got != tc.want {
				t.Errorf("home link = %q (present %v), want %q", got, ok, tc.want)
			}
			if !strings.Contains(recorder.Body.String(), i18n.T(httptest.NewRequest(http.MethodGet, "/", nil).Context(), "errors.page.home_link")) {
				t.Errorf("the link has no label")
			}
		})
	}

	outside := func(errorPages func(http.Handler) http.Handler) string {
		handler := errorPages(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "missing", http.StatusForbidden)
		}))
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/missing", nil))
		return recorder.Body.String()
	}
	if got, ok := homeLink(outside(ErrorPages)); ok {
		t.Errorf("an error page outside a panel links to %q", got)
	}
	if got, _ := homeLink(outside(ErrorPagesWithHome("/dashboard"))); got != "/dashboard" {
		t.Errorf("an error page outside a panel with a route links to %q, want /dashboard", got)
	}
}
