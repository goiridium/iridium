package iridium

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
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
	cfg.AppEnv = "test"

	feedback := form.NewForm[externalFeedback](nil).
		Schema(components.NewInputResolvable[externalFeedback, string]("Message").Label("Your message"))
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
