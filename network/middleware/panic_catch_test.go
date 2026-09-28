package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/i18n"
)

// A handler that panics after writing more than Compression's 512-byte buffer
// has started a gzip body. RecoveryMiddleware used to append its plain-text
// error to that body; the client got a 200 whose gzip stream ended in text.
// The connection must be aborted instead.
func TestRecoveryAbortsAResponseThatHasStarted(t *testing.T) {
	server := httptest.NewServer(RecoveryMiddleware(Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

// Before anything is written the panic still gets the plain 500.
func TestRecoveryAnswersAPanicBeforeTheResponse(t *testing.T) {
	recorder := httptest.NewRecorder()
	RecoveryMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", recorder.Code)
	}
}

// Spa captures a full page to wrap it in the shell, so Compression must not
// compress into that capture, even with RecoveryMiddleware between them.
func TestCompressionSeesSpaThroughRecovery(t *testing.T) {
	expected := "<main>" + strings.Repeat("full page content", 80) + "</main>"
	handler := RecoveryMiddleware(Compression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
