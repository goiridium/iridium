package example

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

var emailInput = regexp.MustCompile(`<input[^>]*name="Email"[^>]*>`)

// The generated ViewPage disabled the form definition it was given. Passing
// one form to several helpers is natural (ViewPage(f), then EditPage(f) and
// CreatePage(f)), and every page built from it after ViewPage was disabled:
// its fields rendered disabled and it could not save.
func TestPageHelpersLeaveTheFormTheyAreGivenUnchanged(t *testing.T) {
	defaults.RegisterDefaultViews()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)

	f := Form().Schema(FormInput("Email"))
	_ = ViewPage(f)
	create := CreatePage(f)
	if f.DisabledBool.StaticValue {
		t.Error("ViewPage disabled the form it was given")
	}

	create.CompileRoute("")
	mux := http.NewServeMux()
	create.RegisterRoutes(wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/create", nil))
	input := emailInput.FindString(response.Body.String())
	if response.Code != http.StatusOK || input == "" {
		t.Fatalf("create page: status %d, Email input %q", response.Code, input)
	}
	if regexp.MustCompile(`\sdisabled[\s=>]`).MatchString(input) {
		t.Errorf("the create page built after ViewPage renders its fields disabled: %s", input)
	}
}

// The example login's email field was live: every pause while typing it
// re-rendered the form, which wiped the password, and submitting within the
// debounce raced the live request into "This form can no longer be
// continued". The email field gains nothing from being live.
func TestTheLoginPagesEmailIsNotLive(t *testing.T) {
	defaults.RegisterDefaultViews()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)

	login := UserLoginPage()
	login.Slug("/login")
	mux := http.NewServeMux()
	login.RegisterRoutes(wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, login.GetRoutePattern(), nil))
	input := emailInput.FindString(response.Body.String())
	if response.Code != http.StatusOK || input == "" {
		t.Fatalf("login page: status %d, Email input %q", response.Code, input)
	}
	if regexp.MustCompile(`data-iridium-live-field|hx-trigger`).MatchString(input) {
		t.Errorf("the login page's email field is live: %s", input)
	}
}
