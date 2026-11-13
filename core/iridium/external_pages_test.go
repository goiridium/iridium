package iridium

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	pagepanel "github.com/goiridium/iridium/core/page/panel"
)

type externalFeedback struct {
	ID      uint
	Message string
}

// RegisterExternalPages stored its pages, but nothing registered their routes,
// so every page outside a panel answered 404.
func TestRegisterExternalPagesServesThePages(t *testing.T) {
	previousConfig, previousApp := config.Config, App
	t.Cleanup(func() { config.Config, App = previousConfig, previousApp })
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = config.EnvTest

	feedback := form.NewForm[externalFeedback](nil).
		Schema(components.NewInputResolvable[externalFeedback]("Message").Label("Your message"))
	mux := http.NewServeMux()
	NewIridiumApp(cfg).
		RegisterExternalPages(pagepanel.NewFormPage[externalFeedback]("Feedback", "feedback", feedback)).
		Initialize(mux)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/feedback", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET /feedback = %d, want 200", response.Code)
	}
	if !strings.Contains(response.Body.String(), "Your message") {
		t.Fatal("the external page did not render its form")
	}
}

// A page outside every panel is standalone too: it has #content for its
// reloads but no notification stream, which only panels serve, and answers
// a reload with its content alone.
func TestAnExternalPageIsAStandalonePage(t *testing.T) {
	previousConfig, previousApp := config.Config, App
	t.Cleanup(func() { config.Config, App = previousConfig, previousApp })
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = config.EnvTest

	feedback := form.NewForm[externalFeedback](nil).
		Schema(components.NewInputResolvable[externalFeedback]("Message").Label("Your message"))
	mux := http.NewServeMux()
	NewIridiumApp(cfg).
		RegisterExternalPages(pagepanel.NewFormPage[externalFeedback]("Feedback", "feedback", feedback)).
		Initialize(mux)

	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/feedback", nil))
	if body := page.Body.String(); !strings.Contains(body, `id="content"`) || strings.Contains(body, "global_sse") {
		t.Fatalf("the external page should have #content and no notification stream: %s", body)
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
