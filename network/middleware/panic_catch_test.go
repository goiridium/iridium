package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/apptest"
)

// A handler that panics after writing more than Compression's 512-byte buffer
// has started a gzip body. Recovery used to append its plain-text
// error to that body; the client got a 200 whose gzip stream ended in text.
// The connection must be aborted instead.
func TestRecoveryAbortsAResponseThatHasStarted(t *testing.T) {
	server := httptest.NewServer(Recovery(Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<table>" + strings.Repeat("<tr><td>row</td></tr>", 60)))
		panic("renderer failed half way")
	}))))
	t.Cleanup(server.Close)

	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	request, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	request.Header.Set("Accept-Encoding", "gzip")
	response, err := client.Do(request)
	if err != nil {
		return // aborted before the headers left the server's buffer: a failed response
	}
	defer response.Body.Close()
	body, readErr := io.ReadAll(response.Body)
	if bytes.Contains(body, []byte(i18n.T("errors.internal"))) {
		t.Fatalf("the error message was appended to the started gzip body (Content-Encoding %q)", response.Header.Get("Content-Encoding"))
	}
	if readErr == nil {
		t.Fatal("the response ended normally; want the connection aborted so the client sees a failed response")
	}
}

// A panic was only logged, so an app sending its errors to a tracker never
// saw the worst of them. It reaches the app's ErrorReporter as a
// *report.Panic, with the request and the stack.
func TestRecoveryReportsThePanic(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	var got *report.Panic
	var gotRequest *http.Request
	apptest.Config().ErrorReporter = func(r *http.Request, err error) {
		gotRequest = r
		errors.As(err, &got)
	}

	request := httptest.NewRequest(http.MethodPost, "/admin/orders", nil)
	recorder := httptest.NewRecorder()
	Recovery(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("index out of range")
	})).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", recorder.Code)
	}
	if got == nil || got.Value != "index out of range" || !bytes.Contains(got.Stack, []byte("TestRecoveryReportsThePanic")) {
		t.Fatalf("reported %#v; want the panic with its stack", got)
	}
	if gotRequest == nil || gotRequest.URL.Path != "/admin/orders" {
		t.Fatal("the panic was reported without its request")
	}
}

// Before anything is written the panic still gets the plain 500.
func TestRecoveryAnswersAPanicBeforeTheResponse(t *testing.T) {
	recorder := httptest.NewRecorder()
	Recovery(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", recorder.Code)
	}
}

// Spa captures a full page to wrap it in the shell, so Compression must not
// compress into that capture, even with Recovery between them.
func TestCompressionSeesSpaThroughRecovery(t *testing.T) {
	expected := "<main>" + strings.Repeat("full page content", 80) + "</main>"
	handler := Recovery(Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(expected))
	})))
	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	recorder := httptest.NewRecorder()
	captured := &responseWriter{ResponseWriter: recorder, body: &bytes.Buffer{}, status: http.StatusOK}

	handler.ServeHTTP(captured, request)

	if got := recorder.Header().Get("Content-Encoding"); got != "" || captured.body.String() != expected {
		t.Fatalf("the Spa capture was compressed (Content-Encoding %q)", got)
	}
}

// A panic before Compression's 512-byte buffer fills has sent nothing, so the
// client must get a clean 500, not an aborted connection or the partial
// fragment followed by the error.
func TestRecoveryAnswersAPanicBehindAnUnsentCompressionBuffer(t *testing.T) {
	handler := Recovery(Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<p>partial</p>"))
		panic("renderer failed")
	})))
	request := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	request.Header.Set("HX-Request", "true")
	recorder := httptest.NewRecorder()

	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("the connection was aborted (%v); nothing had been sent", recovered)
			}
		}()
		handler.ServeHTTP(recorder, request)
	}()

	if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), "partial") {
		t.Fatalf("status %d, body %q; want a clean 500", recorder.Code, recorder.Body.String())
	}
}
