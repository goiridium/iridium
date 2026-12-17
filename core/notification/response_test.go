package notification

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/network/sse"
)

var responseTailPattern = regexp.MustCompile(`<!--iridium-toasts:([A-Za-z0-9+/=]+)-->$`)

// toastsIn returns the toasts body ends with, and the body before them.
func toastsIn(t *testing.T, body string) (toasts []NotifySSE, rest string) {
	t.Helper()
	match := responseTailPattern.FindStringSubmatch(body)
	if match == nil {
		return nil, body
	}
	payload, err := base64.StdEncoding.DecodeString(match[1])
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload, &toasts); err != nil {
		t.Fatal(err)
	}
	return toasts, strings.TrimSuffix(body, match[0])
}

// sendAndAnswer answers a request with a handler that sends a toast and then runs
// respond, behind InResponse.
func sendAndAnswer(broker *sse.Broker, htmx bool, respond http.HandlerFunc) string {
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	request = request.WithContext(sse.NewContext(request.Context(), broker))
	if htmx {
		request.Header.Set("HX-Request", "true")
	}
	response := httptest.NewRecorder()
	InResponse(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		New("Échec --> de la connexion").Danger().Send(&ctx)
		respond(w, r)
	})).ServeHTTP(response, request)
	return response.Body.String()
}

// A toast went to the browser over its notification stream alone, so one sent
// before the stream opened, while it reconnected or under another anonymous ID
// was lost: a refused sign-in showed nothing at all.
func TestAResponseCarriesTheToastsItsRequestSent(t *testing.T) {
	html := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte("<form></form>"))
	}
	// What an action that writes nothing is answered with.
	empty := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
	}
	for name, respond := range map[string]http.HandlerFunc{
		"markup": html, "an empty body": empty, "nothing written": func(http.ResponseWriter, *http.Request) {},
	} {
		// No page has a stream open on this broker.
		broker := sse.NewBroker()
		toasts, _ := toastsIn(t, sendAndAnswer(broker, true, respond))
		if len(toasts) != 1 {
			t.Fatalf("%s: the response carries %d toasts, want 1", name, len(toasts))
		}
		if !strings.Contains(toasts[0].HTML, "Échec --&gt; de la connexion") || toasts[0].TypeStr != "danger" {
			t.Errorf("%s: the response's toast is %+v", name, toasts[0])
		}
		// The person's other pages get the same toast, under the same ID.
		if sent := <-broker.Notifier; !strings.Contains(sent.Content, toasts[0].ID) {
			t.Errorf("%s: the stream's copy %s has another ID than %q", name, sent.Content, toasts[0].ID)
		}
	}
	if _, rest := toastsIn(t, sendAndAnswer(nil, true, html)); rest != "<form></form>" {
		t.Errorf("the rest of the body is %q", rest)
	}
}

// The browser puts a toast's HTML on the page as it is. In CSPMode the
// response's nonce tells the server's toasts from a comment like theirs in
// what the response shows.
func TestAResponsesToastsCarryItsNonceInCSPMode(t *testing.T) {
	withCSPMode(t, true)
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	request.Header.Set("HX-Request", "true")
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.NonceKey, "response-nonce"))
	response := httptest.NewRecorder()
	InResponse(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		New("Saved").Send(&ctx)
	})).ServeHTTP(response, request)
	if body := response.Body.String(); !strings.HasPrefix(body, `<!--iridium-toasts:nonce="response-nonce" `) {
		t.Errorf("the response's toasts don't begin with its nonce: %.80q", body)
	}
}

// A body that isn't markup for the page stays as its handler wrote it.
func TestAResponseThatIsNotMarkupCarriesNoToasts(t *testing.T) {
	write := func(status int, body string, headers ...string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			for i := 0; i < len(headers); i += 2 {
				w.Header().Set(headers[i], headers[i+1])
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}
	}
	for name, respond := range map[string]http.HandlerFunc{
		"a message":         write(http.StatusOK, "done", "Content-Type", "text/plain; charset=utf-8"),
		"an error":          write(http.StatusForbidden, ""),
		"JSON":              write(http.StatusOK, `{"ok":true}`, "Content-Type", "application/json"),
		"a downloaded page": write(http.StatusOK, "<p>Report</p>", "Content-Type", "text/html", "Content-Disposition", `attachment; filename="report.html"`),
		"a compressed one":  write(http.StatusOK, "\x1f\x8b", "Content-Type", "text/html", "Content-Encoding", "gzip"),
		"a sized page":      write(http.StatusOK, "<p>Hello</p>", "Content-Type", "text/html", "Content-Length", "12"),
	} {
		if body := sendAndAnswer(sse.NewBroker(), true, respond); strings.Contains(body, "iridium-toasts") {
			t.Errorf("%s got toasts: %q", name, body)
		}
	}
	// Only htmx's requests are read by the script that takes them off.
	page := write(http.StatusOK, "<p>Hello</p>", "Content-Type", "text/html")
	if body := sendAndAnswer(sse.NewBroker(), false, page); body != "<p>Hello</p>" {
		t.Errorf("a page load got %q", body)
	}
}

// Work that outlives the request (a goroutine an action started) sends once
// the response is written; its toast goes over the stream.
func TestAToastSentAfterTheResponseGoesOverTheStream(t *testing.T) {
	broker := sse.NewBroker()
	var late ctxbase.Context
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request = request.WithContext(sse.NewContext(request.Context(), broker))
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	InResponse(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		late = ctxbase.NewContext(r, w)
	})).ServeHTTP(response, request)

	New("Export ready").Send(&late)
	if body := response.Body.String(); body != "" {
		t.Errorf("the finished response got %q", body)
	}
	if sent := <-broker.Notifier; !strings.Contains(sent.Content, "Export ready") {
		t.Errorf("the stream got %s", sent.Content)
	}
}
