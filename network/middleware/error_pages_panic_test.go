package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/routes"
)

// scaffolded gives handler the middleware a new app's panel has around its
// pages: Recovery in Middleware, the rest in PanelMiddleware.
func scaffolded(handler http.HandlerFunc) http.Handler {
	return Recovery(Compression(Spa(ErrorPages(handler))))
}

func panelRequest(method string, headers map[string]string) *http.Request {
	request := httptest.NewRequest(method, "/admin/orders", nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.Panel, &panel.Panel{}))
	request.Header.Set("Accept-Encoding", "gzip")
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	return request
}

// recordReports installs a config whose reporter keeps what it is told.
func recordReports(t *testing.T) *[]error {
	t.Helper()
	viewdefaults.RegisterDefaultViews()
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	var reports []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reports = append(reports, err) }
	return &reports
}

// serveOrAbort reports whether handler aborted the connection instead of
// answering.
func serveOrAbort(handler http.Handler, w http.ResponseWriter, r *http.Request) (aborted bool) {
	defer func() {
		if value := recover(); value != nil {
			if value != http.ErrAbortHandler {
				panic(value)
			}
			aborted = true
		}
	}()
	handler.ServeHTTP(w, r)
	return false
}

func plainBody(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	if recorder.Header().Get("Content-Encoding") == "gzip" {
		return gzipBody(t, recorder)
	}
	return recorder.Body.String()
}

// A panic while a page renders unwound past ErrorPages to Recovery, whose
// plain message left the user on a white page without the panel or a way
// back. It gets the page (or, for htmx, the toast's text) any other 500 has,
// is reported once, and says nothing of the panic.
func TestErrorPagesAnswersAPanic(t *testing.T) {
	const secret = "pq: password authentication failed"
	for _, tc := range []struct {
		name    string
		headers map[string]string
		written string
		htmx    bool
	}{
		{"full page", nil, "", false},
		{"full page partly rendered", nil, strings.Repeat("<p>partial</p>", 600), false},
		{"htmx request", map[string]string{"HX-Request": "true"}, "", true},
		{"htmx request partly rendered", map[string]string{"HX-Request": "true"}, "<p>partial</p>", true},
		{"panel link partly rendered", map[string]string{"HX-Request": "true", "HX-Target": "div#content"}, "<p>partial</p>", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reports := recordReports(t)
			recorder := httptest.NewRecorder()
			aborted := serveOrAbort(scaffolded(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("HX-Trigger", `{"notify":{"message":"Saved"}}`)
				if tc.written != "" {
					_, _ = io.WriteString(w, tc.written)
				}
				panic(secret)
			}), recorder, panelRequest(http.MethodGet, tc.headers))

			if aborted || recorder.Code != http.StatusInternalServerError {
				t.Fatalf("aborted %v, status %d; want the panel's 500", aborted, recorder.Code)
			}
			got, description := plainBody(t, recorder), i18n.T("errors.page.internal_desc")
			if tc.htmx && got != description {
				t.Errorf("body %q, want the toast's %q", got, description)
			}
			if !tc.htmx && (!strings.HasPrefix(got, "<!doctype html>") || !strings.Contains(got, description)) {
				t.Errorf("body %.200q, want the 500 page", got)
			}
			if strings.Contains(got, secret) || strings.Contains(got, "partial") {
				t.Errorf("the page shows the panic or what was written before it: %q", got)
			}
			if recorder.Header().Get("HX-Trigger") != "" || recorder.Header().Get(routes.NavRouteHeader) != "" {
				t.Errorf("the 500 carries headers of the page that failed: %v", recorder.Header())
			}
			if len(*reports) != 1 {
				t.Fatalf("reported %d times: %v; want once", len(*reports), *reports)
			}
			reported, ok := (*reports)[0].(*report.Panic)
			if !ok || reported.Value != secret || !bytes.Contains(reported.Stack, []byte("TestErrorPagesAnswersAPanic")) {
				t.Errorf("reported %#v, want the panic with the stack it came from", (*reports)[0])
			}
		})
	}
}

// What has gone out can't be replaced. The panic goes on to Recovery, which
// aborts the connection (a compressed page, a stream) or, when a middleware
// of the app's between them still holds the page, answers as it did before.
// Either way it is reported once.
func TestErrorPagesLeavesAStartedResponseToRecovery(t *testing.T) {
	written := strings.Repeat("<p>partial</p>", 600)
	page := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, written)
		panic("renderer failed half way")
	}
	stream := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, ": connection established\n\n")
		w.(http.Flusher).Flush()
		panic("stream failed")
	}
	logged := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(&statusRecorder{ResponseWriter: w}, r)
		})
	}
	for _, tc := range []struct {
		name    string
		handler http.Handler
		headers map[string]string
		aborted bool
	}{
		{"htmx request already compressed", scaffolded(page), map[string]string{"HX-Request": "true"}, true},
		{"stream", scaffolded(stream), map[string]string{"Accept": "text/event-stream"}, true},
		{"page behind the app's own middleware", Recovery(Compression(Spa(logged(ErrorPages(http.HandlerFunc(page)))))), nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reports := recordReports(t)
			recorder := httptest.NewRecorder()
			if aborted := serveOrAbort(tc.handler, recorder, panelRequest(http.MethodGet, tc.headers)); aborted != tc.aborted {
				t.Fatalf("aborted %v, want %v (status %d)", aborted, tc.aborted, recorder.Code)
			}
			if !tc.aborted && (recorder.Code != http.StatusInternalServerError || strings.TrimSpace(recorder.Body.String()) != i18n.T("errors.internal")) {
				t.Errorf("status %d, body %.200q; want Recovery's plain 500", recorder.Code, recorder.Body.String())
			}
			if len(*reports) != 1 {
				t.Errorf("reported %d times: %v; want once", len(*reports), *reports)
			}
		})
	}
}

// statusRecorder is what an app's own logging middleware wraps a writer in.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// A handler that aborts its connection on purpose (httputil.ReverseProxy
// does) isn't a failure: nothing is reported or answered.
func TestErrorPagesLetsAnAbortThrough(t *testing.T) {
	reports := recordReports(t)
	recorder := httptest.NewRecorder()
	aborted := serveOrAbort(scaffolded(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}), recorder, panelRequest(http.MethodGet, nil))
	if !aborted || len(*reports) != 0 || recorder.Body.Len() != 0 {
		t.Fatalf("aborted %v, reported %v, body %q; want an abort alone", aborted, *reports, recorder.Body.String())
	}
}

type brokenErrorView struct{}

// An app's own error view can fail as its page did. The panic, or the error,
// gets the plain message, never half of the view.
func TestAnErrorPageThatFailsGetsAPlainMessage(t *testing.T) {
	reports := recordReports(t)
	standard, _ := registry.StaticViewFor(viewname.ErrorInternalServerErrorView)
	registry.OverrideStaticView(viewname.ErrorInternalServerErrorView, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if ctx.Value(brokenErrorView{}) == nil {
			return standard.Render(ctx, w)
		}
		_, _ = io.WriteString(w, "<h1>half of the view")
		panic("the view failed too")
	}))
	request := panelRequest(http.MethodGet, nil)
	// A standalone page's answer isn't held by Spa.
	ctx := context.WithValue(request.Context(), ctxkeys.StandalonePage, true)
	request = request.WithContext(context.WithValue(ctx, brokenErrorView{}, true))
	recorder := httptest.NewRecorder()
	aborted := serveOrAbort(scaffolded(func(http.ResponseWriter, *http.Request) {
		panic("the page failed")
	}), recorder, request)

	if aborted || recorder.Code != http.StatusInternalServerError || strings.TrimSpace(recorder.Body.String()) != i18n.T("errors.internal") {
		t.Fatalf("aborted %v, status %d, body %.200q; want the plain 500", aborted, recorder.Code, recorder.Body.String())
	}
	if len(*reports) != 2 {
		t.Errorf("reported %v; want the page's panic and the view's", *reports)
	}
}

// The length a handler declared for the page it didn't finish isn't the
// error page's, which the server would cut off there.
func TestAPanicsPageIsSentWhole(t *testing.T) {
	recordReports(t)
	handler := scaffolded(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Length", "14")
		_, _ = io.WriteString(w, "<p>partial</p>")
		panic("renderer failed")
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.Panel, &panel.Panel{})))
	}))
	t.Cleanup(server.Close)
	// Compressing a page drops its length, so ask for it as it is.
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	response, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusInternalServerError || !bytes.HasSuffix(bytes.TrimSpace(got), []byte("</html>")) {
		t.Fatalf("status %d, read error %v, %d bytes ending %q; want the whole page", response.StatusCode, err, len(got), got[max(0, len(got)-40):])
	}
}
