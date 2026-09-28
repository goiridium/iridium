package middleware

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel"
)

func reviewerPanicAfter(body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("HX-Trigger", `{"notify":{"message":"Saved"}}`)
		_, _ = w.Write([]byte(body))
		panic("boom")
	})
}

func reviewerWithPanel(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.Panel, &panel.Panel{})))
	})
}

func reviewerFetch(t *testing.T, name string, handler http.Handler, headers map[string]string) {
	server := httptest.NewServer(handler)
	defer server.Close()
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/admin/users", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	transport := &http.Transport{DisableCompression: true}
	resp, err := (&http.Client{Transport: transport}).Do(req)
	if err != nil {
		t.Logf("%s: transport error %v", name, err)
		return
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	t.Logf("%s: status %d, Content-Encoding %q, HX-Trigger %q, body %q, read err %v", name, resp.StatusCode, resp.Header.Get("Content-Encoding"), resp.Header.Get("HX-Trigger"), strings.TrimSpace(string(b)), err)
}

// Recovery mounted inside Spa (AppendPanelMiddleware): nothing has reached the
// client on a full navigation, Spa is still buffering.
func TestReviewerRecoveryInsideSpaFullPage(t *testing.T) {
	reviewerFetch(t, "Compression(Spa(ErrorPages(Recovery(h)))) htmx small", reviewerWithPanel(Compression(Spa(ErrorPages(RecoveryMiddleware(reviewerPanicAfter("<p>partial</p>")))))), map[string]string{"Accept-Encoding": "gzip", "HX-Request": "true"})
	reviewerFetch(t, "Spa(Recovery(h)) full page", reviewerWithPanel(Spa(RecoveryMiddleware(reviewerPanicAfter("<p>partial</p>")))), nil)
	reviewerFetch(t, "Spa(ErrorPages(Recovery(h))) full page", reviewerWithPanel(Spa(ErrorPages(RecoveryMiddleware(reviewerPanicAfter("<p>partial</p>"))))), nil)
}

// Recovery mounted outside (Middleware): the intended order.
func TestReviewerRecoveryOutsideSpa(t *testing.T) {
	reviewerFetch(t, "Recovery(Compression(Spa(h))) full page", reviewerWithPanel(RecoveryMiddleware(Compression(Spa(reviewerPanicAfter("<p>partial</p>"))))), map[string]string{"Accept-Encoding": "gzip"})
	reviewerFetch(t, "Recovery(Compression(Spa(h))) htmx small", reviewerWithPanel(RecoveryMiddleware(Compression(Spa(reviewerPanicAfter("<p>partial</p>"))))), map[string]string{"Accept-Encoding": "gzip", "HX-Request": "true"})
	reviewerFetch(t, "Recovery(Compression(Spa(h))) htmx large", reviewerWithPanel(RecoveryMiddleware(Compression(Spa(reviewerPanicAfter(strings.Repeat("x", 600)))))), map[string]string{"Accept-Encoding": "gzip", "HX-Request": "true"})
}

// The same inside-Spa order with the default views registered, as in an app.
func TestReviewerRecoveryInsideSpaWithViews(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	reviewerFetch(t, "views: Spa(ErrorPages(Recovery(h))) full page", reviewerWithPanel(Spa(ErrorPages(RecoveryMiddleware(reviewerPanicAfter("<p>partial</p>"))))), nil)
	reviewerFetch(t, "views: Spa(Recovery(h)) full page", reviewerWithPanel(Spa(RecoveryMiddleware(reviewerPanicAfter("<p>partial</p>")))), nil)
}
