package iridium

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

type standaloneFeedback struct {
	ID      uint
	Message string
}

// RegisterStandalonePages stored its pages, but nothing registered their routes,
// so every page outside a panel answered 404.
func TestRegisterStandalonePagesServesThePages(t *testing.T) {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = config.EnvTest

	feedback := form.New[standaloneFeedback](nil).
		Schema(fields.NewInput[standaloneFeedback]("Message").Label("Your message"))
	mux := http.NewServeMux()
	newTestApp(t, cfg).
		RegisterStandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback", feedback)).
		Initialize(mux)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/feedback", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET /feedback = %d, want 200", response.Code)
	}
	if !strings.Contains(response.Body.String(), "Your message") {
		t.Fatal("the standalone page did not render its form")
	}
}

// A sub-page of a page outside every panel answered at the root of the site,
// without its parent's route. It is beneath its parent, where the tab links.
func TestAPageBeneathAnExternalPageIsBeneathItsRoute(t *testing.T) {
	cfg := keyedConfig()
	cfg.AppEnv = config.EnvTest
	mux := http.NewServeMux()
	newTestApp(t, cfg).
		RegisterStandalonePages(pages.NewCustomPanelPage("Guide", "/guide").
			SubPages(pages.NewCustomPanelPage("Setup", "/setup").Content(templ.Raw("First steps"))).
			NestedPages("parts", pages.NewCustomPanelPage("Spare", "/spare").Content(templ.Raw("In the box")))).
		Initialize(mux)

	get := func(path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}
	if body := get("/guide").Body.String(); !strings.Contains(body, `href="/guide/setup"`) {
		t.Errorf("the page's tab doesn't link to /guide/setup: %s", body)
	}
	for path, shows := range map[string]string{"/guide/setup": "First steps", "/guide/parts/spare": "In the box"} {
		if response := get(path); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), shows) {
			t.Errorf("GET %s: status %d, want the page that says %q", path, response.Code, shows)
		}
	}
	for _, path := range []string{"/setup", "/spare"} {
		if response := get(path); response.Code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", path, response.Code)
		}
	}
}

// A page outside every panel is standalone too: it has #content for its
// reloads but no notification stream, which only panels serve, and answers
// a reload with its content alone.
func TestAnExternalPageIsAStandalonePage(t *testing.T) {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = config.EnvTest

	feedback := form.New[standaloneFeedback](nil).
		Schema(fields.NewInput[standaloneFeedback]("Message").Label("Your message"))
	mux := http.NewServeMux()
	newTestApp(t, cfg).
		RegisterStandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback", feedback)).
		Initialize(mux)

	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/feedback", nil))
	if body := page.Body.String(); !strings.Contains(body, `id="content"`) || strings.Contains(body, "global_sse") {
		t.Fatalf("the standalone page should have #content and no notification stream: %s", body)
	}

	reload := httptest.NewRequest(http.MethodGet, "/feedback", nil)
	reload.Header.Set("HX-Request", "true")
	reload.Header.Set("HX-Target", "#content")
	reload.Header.Set("HX-Current-URL", "http://example.com/feedback")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, reload)
	if body := response.Body.String(); !strings.Contains(body, "Your message") || strings.Contains(strings.ToLower(body), "<html") {
		t.Fatalf("the reload should answer with the content alone: %s", body)
	}
}

// A page outside every panel has no notification stream, so a toast sent from
// it never showed. Its response carries the toast.
func TestAnExternalPageShowsTheToastsItsRequestsSend(t *testing.T) {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = config.EnvTest

	feedback := form.New[standaloneFeedback](nil).
		Schema(fields.NewInput[standaloneFeedback]("Message").Label("Your message"))
	mux := http.NewServeMux()
	newTestApp(t, cfg).
		RegisterStandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback", feedback).
			ViewFn(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
				ctx := ctxbase.NewContext(r, w)
				notification.New("Welcome back").Send(&ctx)
				return f.Component(), nil
			})).
		Initialize(mux)

	request := httptest.NewRequest(http.MethodGet, "/feedback", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if body := response.Body.String(); !strings.Contains(body, "Your message") || strings.Count(body, "<!--iridium-toasts:") != 1 {
		t.Fatalf("the response (%d) should end with its toast: %s", response.Code, body)
	}
}
