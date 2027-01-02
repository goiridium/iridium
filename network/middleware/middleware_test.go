package middleware

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/i18n"
	"github.com/gorilla/sessions"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// okHandler is a simple handler that writes 200 OK with "OK" in the body.
var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
})

func body(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	b, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("reading response body: %v", err)
	}
	return string(b)
}

func gzipBody(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	reader, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("opening gzip response: %v", err)
	}
	defer reader.Close()
	b, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("reading gzip response: %v", err)
	}
	return string(b)
}

// ---------------------------------------------------------------------------
// Recovery
// ---------------------------------------------------------------------------

func TestRecoveryMiddleware_PanicReturns500(t *testing.T) {
	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("something went wrong")
	})

	handler := Recovery(panicHandler)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rec.Code)
	}

	got := body(t, rec)
	if !strings.Contains(got, i18n.T("errors.internal")) {
		t.Errorf("expected body to contain %q, got %q", i18n.T("errors.internal"), got)
	}
}

func TestRecoveryMiddleware_NoPanicPassesThrough(t *testing.T) {
	handler := Recovery(okHandler)
	req := httptest.NewRequest(http.MethodGet, "/foo", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if got := body(t, rec); got != "OK" {
		t.Errorf("expected body 'OK', got %q", got)
	}
}

func TestErrorPages_PreservesValidationResponse(t *testing.T) {
	expected := `<form><p class="ir-validation-message-primary">Required</p></form>`
	handler := ErrorPages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Iridium-Validation", "true")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(expected))
	}))
	req := httptest.NewRequest(http.MethodPost, "/cities/create/form", nil)
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", rec.Code)
	}
	if got := rec.Header().Get("X-Iridium-Validation"); got != "true" {
		t.Fatalf("expected validation header, got %q", got)
	}
	if got := body(t, rec); got != expected {
		t.Fatalf("expected validation body to pass through, got %q", got)
	}
}

func TestErrorPages_PreservesOuterMiddlewareHeaders(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Inner", "inner")
		_, _ = w.Write([]byte("OK"))
	})
	handlerWithOuterHeader := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Outer", "outer")
		ErrorPages(handler).ServeHTTP(w, r)
	})

	rec := httptest.NewRecorder()
	handlerWithOuterHeader.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if got := rec.Header().Get("X-Outer"); got != "outer" {
		t.Fatalf("expected outer middleware header to survive, got %q", got)
	}
	if got := rec.Header().Get("X-Inner"); got != "inner" {
		t.Fatalf("expected captured response header to survive, got %q", got)
	}
}

// A form binds its state to an ID kept beside the CSRF token. The CSRF
// middleware issues both in one cookie, outside the error-page capture, and a
// form rendered behind it reads the binding without writing another cookie.
func TestErrorPages_PreservesCSRFWhenAFormEstablishesItsSession(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
	})

	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())

	var bindings []string
	handler := CSRF(ErrorPages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		bindingID := ctx.GetFormBindingID()
		if bindingID == "" {
			t.Error("stateful form did not establish a form binding")
		}
		bindings = append(bindings, bindingID)
		w.WriteHeader(http.StatusNoContent)
	})))

	initial := httptest.NewRecorder()
	handler.ServeHTTP(initial, httptest.NewRequest(http.MethodGet, "http://localhost/repeaters", nil))
	if initial.Code != http.StatusNoContent {
		t.Fatalf("initial form render status = %d, want %d", initial.Code, http.StatusNoContent)
	}

	cookies := initial.Result().Cookies()
	csrfCookie := findCookie(cookies, apptest.Config().CSRFCookieName())
	if csrfCookie == nil {
		t.Fatalf("initial form render lost the CSRF cookie: %v", cookies)
	}
	written := 0
	for _, cookie := range cookies {
		if cookie.Name == apptest.Config().CSRFCookieName() {
			written++
		}
	}
	if written != 1 || findCookie(cookies, apptest.Config().SessionCookieName()) != nil {
		t.Fatalf("the form wrote cookies of its own: %v", initial.Header().Values("Set-Cookie"))
	}

	post := httptest.NewRequest(http.MethodPost, "http://localhost/repeaters/form/action", nil)
	post.AddCookie(csrfCookie)
	post.Header.Set("X-CSRF-Token", initial.Header().Get("X-CSRF-Token"))
	accepted := httptest.NewRecorder()
	handler.ServeHTTP(accepted, post)
	if accepted.Code != http.StatusNoContent {
		t.Fatalf("fresh stateful form submission status = %d, want %d", accepted.Code, http.StatusNoContent)
	}
	if len(bindings) != 2 || bindings[0] != bindings[1] {
		t.Fatalf("form bindings = %q, want the same one for the render and the submission", bindings)
	}
}

func TestErrorPageDescriptionOnlyFormatsDescriptionsThatNeedStatus(t *testing.T) {
	badRequest := errorPageDescription(context.Background(), "errors.page.bad_request_desc", http.StatusBadRequest)
	if badRequest != i18n.T("errors.page.bad_request_desc") {
		t.Fatalf("bad request description was formatted with an unused status: %q", badRequest)
	}
	if strings.Contains(badRequest, "%!") {
		t.Fatalf("bad request description contains a formatting error: %q", badRequest)
	}

	defaultDescription := errorPageDescription(context.Background(), "errors.page.default_desc", http.StatusTeapot)
	if !strings.Contains(defaultDescription, "418") {
		t.Fatalf("default error description lost its status code: %q", defaultDescription)
	}
}

// ---------------------------------------------------------------------------
// Compression
// ---------------------------------------------------------------------------

func TestCompression_GzipsLargeHTMLWhenAccepted(t *testing.T) {
	expected := "<div>" + strings.Repeat("<span>duplicated table cell</span>", 80) + "</div>"
	handler := Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(expected))
	}))
	req := httptest.NewRequest(http.MethodGet, "/admin/table/data", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("expected gzip content encoding, got %q", got)
	}
	if got := gzipBody(t, rec); got != expected {
		t.Fatalf("unexpected decompressed body")
	}
	if got := rec.Header().Values("Vary"); !containsHeaderValue(got, "Accept-Encoding") {
		t.Fatalf("expected Vary to include Accept-Encoding, got %v", got)
	}
}

func TestCompression_LeavesResponsePlainWhenGzipNotAccepted(t *testing.T) {
	expected := "<div>" + strings.Repeat("plain html", 80) + "</div>"
	handler := Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(expected))
	}))
	req := httptest.NewRequest(http.MethodGet, "/admin/table/data", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("expected no content encoding, got %q", got)
	}
	if got := body(t, rec); got != expected {
		t.Fatalf("expected plain body")
	}
}

func TestCompression_SkipsEventStreamRequests(t *testing.T) {
	expected := strings.Repeat("data: message\n\n", 80)
	handler := Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(expected))
	}))
	req := httptest.NewRequest(http.MethodGet, "/admin/sse", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("Accept", "text/event-stream")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("expected event-stream response to stay uncompressed, got %q", got)
	}
	if got := body(t, rec); got != expected {
		t.Fatalf("expected event-stream body to pass through")
	}
}

func TestSpa_PassesEventStreamsThroughWithFlushing(t *testing.T) {
	flusherAvailable := false
	handler := Spa(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, flusherAvailable = w.(http.Flusher)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: ready\n\n"))
	}))
	req := httptest.NewRequest(http.MethodGet, "/admin/logs/stream", nil)
	req.Header.Set("Accept", "text/event-stream")
	req = req.WithContext(context.WithValue(req.Context(), ctxkeys.Panel, &panel.Panel{}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !flusherAvailable {
		t.Fatal("expected event stream handler to receive an http.Flusher")
	}
	if got := body(t, rec); got != "data: ready\n\n" {
		t.Fatalf("unexpected event stream body %q", got)
	}
}

func TestCompression_SkipsSpaCaptureWriter(t *testing.T) {
	expected := "<main>" + strings.Repeat("full page content", 80) + "</main>"
	handler := Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(expected))
	}))
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	captured := &responseWriter{
		ResponseWriter: rec,
		body:           &bytes.Buffer{},
		status:         http.StatusOK,
	}

	handler.ServeHTTP(captured, req)

	if got := rec.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("expected Spa capture to stay uncompressed, got %q", got)
	}
	if got := captured.body.String(); got != expected {
		t.Fatalf("expected captured body to stay plain")
	}
}

// A handler may send its headers before it has anything to write: a slow
// export does, for the browser to show the download. Compression let them go
// out without the status, and without saying that the body would be gzipped.
func TestCompression_HeadersSentFirstDescribeTheBody(t *testing.T) {
	expected := strings.Repeat("1,Ada,12.50\n", 200)
	for contentType, compressed := range map[string]bool{"text/csv": true, "application/zip": false} {
		server := httptest.NewServer(Compression(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)
			w.WriteHeader(http.StatusAccepted)
			w.(http.Flusher).Flush()
			_, _ = io.WriteString(w, expected)
		})))
		t.Cleanup(server.Close)
		response, err := server.Client().Get(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		got, err := io.ReadAll(response.Body)
		if err != nil || string(got) != expected {
			t.Errorf("%s: got %.60q (%v), want the body as it was written", contentType, got, err)
		}
		if response.StatusCode != http.StatusAccepted || response.Uncompressed != compressed {
			t.Errorf("%s: status %d, sent compressed %v; want 202 and %v", contentType, response.StatusCode, response.Uncompressed, compressed)
		}
	}
}

func containsHeaderValue(values []string, expected string) bool {
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), expected) {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// RemoveTrailingSlash
// ---------------------------------------------------------------------------

func TestRemoveTrailingSlash(t *testing.T) {
	cases := []struct {
		name            string
		pattern         string
		url             string
		wantStatus      int
		wantLocation    string
		wantPassThrough bool
	}{
		{
			name:            "root slash is kept as-is",
			pattern:         "/",
			url:             "/",
			wantStatus:      http.StatusOK,
			wantPassThrough: true,
		},
		{
			name:         "trailing slash redirects",
			pattern:      "/foo/",
			url:          "/foo/",
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "/foo",
		},
		{
			name:            "no trailing slash passes through",
			pattern:         "/foo",
			url:             "/foo",
			wantStatus:      http.StatusOK,
			wantPassThrough: true,
		},
		{
			name:         "query string is preserved in redirect",
			pattern:      "/foo/",
			url:          "/foo/?q=1",
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "/foo?q=1",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("OK"))
			})

			handler := RemoveTrailingSlash(next)
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			// r.Pattern is set by http.ServeMux during routing; set it manually here.
			req.Pattern = tc.pattern
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status: got %d, want %d", rec.Code, tc.wantStatus)
			}

			if tc.wantPassThrough && !called {
				t.Error("expected next handler to be called, but it was not")
			}
			if !tc.wantPassThrough && called {
				t.Error("expected next handler NOT to be called, but it was")
			}

			if tc.wantLocation != "" {
				got := rec.Header().Get("Location")
				if got != tc.wantLocation {
					t.Errorf("Location: got %q, want %q", got, tc.wantLocation)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// MaxRequestBodySize
// ---------------------------------------------------------------------------

func TestMaxRequestBodySize(t *testing.T) {
	const limit int64 = 100

	// Save original and restore after tests so other tests are not affected.
	origLimit := apptest.Config().MaxMultiPartFormSizeBytes
	apptest.Config().MaxMultiPartFormSizeBytes = limit
	t.Cleanup(func() { apptest.Config().MaxMultiPartFormSizeBytes = origLimit })

	t.Run("content length over limit returns 413", func(t *testing.T) {
		handler := MaxRequestBodySize(okHandler)
		req := httptest.NewRequest(http.MethodPost, "/upload", nil)
		req.ContentLength = limit + 1
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("expected status 413, got %d", rec.Code)
		}
		if !strings.Contains(body(t, rec), i18n.T("errors.request_too_large")) {
			t.Errorf("expected body to contain %q, got %q", i18n.T("errors.request_too_large"), rec.Body.String())
		}
	})

	t.Run("content length at limit passes through", func(t *testing.T) {
		handler := MaxRequestBodySize(okHandler)
		req := httptest.NewRequest(http.MethodPost, "/upload", nil)
		req.ContentLength = limit
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}
	})

	t.Run("content length under limit passes through", func(t *testing.T) {
		handler := MaxRequestBodySize(okHandler)
		req := httptest.NewRequest(http.MethodPost, "/upload", nil)
		req.ContentLength = limit - 1
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}
	})
}

// ---------------------------------------------------------------------------
// CORS
// ---------------------------------------------------------------------------

func TestCORSMiddleware(t *testing.T) {
	origOrigins := apptest.Config().AllowedOrigins
	t.Cleanup(func() { apptest.Config().AllowedOrigins = origOrigins })

	apptest.Config().AllowedOrigins = []string{"https://allowed.example.com"}

	t.Run("allowed origin sets Access-Control-Allow-Origin", func(t *testing.T) {
		handler := CORS(okHandler)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", "https://allowed.example.com")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}
		got := rec.Header().Get("Access-Control-Allow-Origin")
		if got != "https://allowed.example.com" {
			t.Errorf("Access-Control-Allow-Origin: got %q, want %q", got, "https://allowed.example.com")
		}
	})

	t.Run("disallowed origin does not set Access-Control-Allow-Origin", func(t *testing.T) {
		handler := CORS(okHandler)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		got := rec.Header().Get("Access-Control-Allow-Origin")
		if got != "" {
			t.Errorf("expected no Access-Control-Allow-Origin header, got %q", got)
		}
	})

	t.Run("OPTIONS preflight returns 204 and skips next handler", func(t *testing.T) {
		called := false
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		})

		handler := CORS(next)
		req := httptest.NewRequest(http.MethodOptions, "/", nil)
		req.Header.Set("Origin", "https://allowed.example.com")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Errorf("expected status 204, got %d", rec.Code)
		}
		if called {
			t.Error("expected next handler NOT to be called for OPTIONS preflight, but it was")
		}
	})

	t.Run("Vary: Origin is always set", func(t *testing.T) {
		handler := CORS(okHandler)

		for _, origin := range []string{"https://allowed.example.com", "https://other.com", ""} {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			vary := rec.Header().Get("Vary")
			if vary != "Origin" {
				t.Errorf("for origin %q: Vary header: got %q, want 'Origin'", origin, vary)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// SecurityHeadersCSP
// ---------------------------------------------------------------------------

func TestSecurityHeadersMiddleware(t *testing.T) {
	cspMode := apptest.Config().CSPMode
	apptest.Config().CSPMode = true
	t.Cleanup(func() { apptest.Config().CSPMode = cspMode })

	handler := SecurityHeadersCSP(okHandler)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	t.Run("Content-Security-Policy is set and non-empty", func(t *testing.T) {
		csp := rec.Header().Get("Content-Security-Policy")
		if csp == "" {
			t.Error("expected Content-Security-Policy header to be set")
		}
		if !strings.Contains(csp, "default-src 'self'") {
			t.Errorf("Content-Security-Policy missing 'default-src': %q", csp)
		}
	})

	t.Run("X-Frame-Options is SAMEORIGIN", func(t *testing.T) {
		got := rec.Header().Get("X-Frame-Options")
		if got != "SAMEORIGIN" {
			t.Errorf("X-Frame-Options: got %q, want 'SAMEORIGIN'", got)
		}
	})

	t.Run("X-Content-Type-Options is nosniff", func(t *testing.T) {
		got := rec.Header().Get("X-Content-Type-Options")
		if got != "nosniff" {
			t.Errorf("X-Content-Type-Options: got %q, want 'nosniff'", got)
		}
	})

	t.Run("X-XSS-Protection is 0", func(t *testing.T) {
		got := rec.Header().Get("X-XSS-Protection")
		if got != "0" {
			t.Errorf("X-XSS-Protection: got %q, want '0'", got)
		}
	})

	t.Run("Referrer-Policy is set", func(t *testing.T) {
		got := rec.Header().Get("Referrer-Policy")
		if got == "" {
			t.Error("expected Referrer-Policy header to be set")
		}
	})

	t.Run("Vary includes HX-Request-Type", func(t *testing.T) {
		if got := rec.Header().Values("Vary"); !containsHeaderValue(got, "HX-Request-Type") {
			t.Fatalf("expected Vary to include HX-Request-Type, got %v", got)
		}
	})
}

func TestSecurityHeadersMiddleware_NonceInContext(t *testing.T) {
	cspMode := apptest.Config().CSPMode
	apptest.Config().CSPMode = true
	t.Cleanup(func() { apptest.Config().CSPMode = cspMode })

	var capturedNonce string
	captureHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		val, _ := r.Context().Value(ctxkeys.NonceKey).(string)
		capturedNonce = val
		w.WriteHeader(http.StatusOK)
	})

	handler := SecurityHeadersCSP(captureHandler)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedNonce == "" {
		t.Error("expected nonce to be set in request context, got empty string")
	}

	// The nonce should also appear in the CSP header.
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, capturedNonce) {
		t.Errorf("CSP header does not contain the nonce %q: %q", capturedNonce, csp)
	}

}

func TestSecurityHeadersMiddleware_NoHSTSOutsideProduction(t *testing.T) {
	origEnv := apptest.Config().AppEnv
	apptest.Config().AppEnv = config.EnvDevelopment
	t.Cleanup(func() { apptest.Config().AppEnv = origEnv })

	handler := SecurityHeadersCSP(okHandler)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	got := rec.Header().Get("Strict-Transport-Security")
	if got != "" {
		t.Errorf("expected no Strict-Transport-Security header in non-production, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// RequireUserAccount
// ---------------------------------------------------------------------------

// withPanelPath injects the panel path the middleware expects in context.
func withPanelPath(req *http.Request, panelPath string) *http.Request {
	ctx := context.WithValue(req.Context(), ctxkeys.PanelPath, panelPath)
	return req.WithContext(ctx)
}

// TestRequireUserAccount_StaleCookieRedirectsToLogin simulates launching a
// second Iridium instance: the browser holds a cookie signed by a DIFFERENT
// secret key, so the store fails to decode it. The middleware must NOT 500 —
// the cookie is a guest's, sent to sign in, which replaces it, so the user
// recovers without clearing the browser's cookies.
func TestRequireUserAccount_StaleCookieRedirectsToLogin(t *testing.T) {
	// Instance A signs a cookie; instance B (our middleware) uses a different key.
	instanceA := sessions.NewCookieStore([]byte("instance-a-secret-key-0123456789"))
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	testauth.Use(t)

	// Produce a cookie as instance A would have written it.
	recA := httptest.NewRecorder()
	reqA := httptest.NewRequest(http.MethodGet, "/admin", nil)
	sessA, _ := instanceA.Get(reqA, apptest.Config().SessionCookieName())
	sessA.Values["user_id"] = "1"
	if err := sessA.Save(reqA, recA); err != nil {
		t.Fatalf("saving instance A session: %v", err)
	}
	staleCookie := recA.Result().Cookies()[0]

	// Hit instance B's middleware carrying instance A's cookie.
	handler := RequireUserAccount(okHandler)
	req := withPanelPath(httptest.NewRequest(http.MethodGet, "/admin", nil), "/admin")
	req.AddCookie(staleCookie)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect (303) on undecodable cookie, got %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/admin/login" {
		t.Errorf("expected redirect to /admin/login, got %q", loc)
	}
}

func TestRequireUserAccount_ExpiredHTMXSessionHardRedirectsToLogin(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	testauth.Use(t)

	cookieRecorder := httptest.NewRecorder()
	cookieRequest := httptest.NewRequest(http.MethodGet, "/admin", nil)
	session, err := apptest.Config().CookieStore().Get(cookieRequest, apptest.Config().SessionCookieName())
	if err != nil {
		t.Fatalf("getting session: %v", err)
	}
	session.Values["user_id"] = "1"
	session.Values["expires_at"] = time.Now().Add(-time.Minute).Unix()
	if err := session.Save(cookieRequest, cookieRecorder); err != nil {
		t.Fatalf("saving expired session: %v", err)
	}

	handler := RequireUserAccount(okHandler)
	req := withPanelPath(httptest.NewRequest(http.MethodGet, "/admin/reports", nil), "/admin")
	req.Header.Set("HX-Request", "true")
	req.AddCookie(cookieRecorder.Result().Cookies()[0])
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTMX redirect response (200), got %d", rec.Code)
	}
	// The guest comes back to the page once signed in (ctx.ReturnPage).
	if redirect := rec.Header().Get("HX-Redirect"); redirect != "/admin/login?return=%2Fadmin%2Freports" {
		t.Fatalf("expected full redirect to /admin/login?return=%%2Fadmin%%2Freports, got %q", redirect)
	}
	if location := rec.Header().Get("Location"); location != "" {
		t.Fatalf("expected no followable Location header, got %q", location)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected no login HTML in the HTMX response, got %q", rec.Body.String())
	}
}
