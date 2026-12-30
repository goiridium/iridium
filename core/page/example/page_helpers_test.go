package example

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

var (
	emailInput    = regexp.MustCompile(`<input[^>]*name="Email"[^>]*>`)
	passwordInput = regexp.MustCompile(`<input[^>]*name="Password"[^>]*>`)
)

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
	input := emailInput.FindString(loginPage(t))
	if input == "" {
		t.Fatal("the login page has no Email input")
	}
	if regexp.MustCompile(`data-iridium-live-field|hx-trigger`).MatchString(input) {
		t.Errorf("the login page's email field is live: %s", input)
	}
}

// The login page's fields asked the browser not to fill them in, a password
// manager's cue to leave the page alone, and then only said that it may. They
// say what they hold.
func TestTheLoginPageLetsTheBrowserFillItIn(t *testing.T) {
	body := loginPage(t)
	for holds, pattern := range map[string]*regexp.Regexp{"username": emailInput, "current-password": passwordInput} {
		input := pattern.FindString(body)
		if input == "" {
			t.Fatalf("the login page has no input for the %s", holds)
		}
		if !strings.Contains(input, `autocomplete="`+holds+`"`) {
			t.Errorf("the login page doesn't say which field holds the %s: %s", holds, input)
		}
	}
}

// The login page's heading, subtitle and button are in the app's language,
// and its two labels were the fields' names, in English.
func TestTheLoginPagesLabelsAreInTheAppsLanguage(t *testing.T) {
	page := loginPageIn(t, "de")
	for _, label := range []*regexp.Regexp{
		regexp.MustCompile(`<label[^>]*for="Email"[^>]*><span class="ir-field-label-inner">E-Mail\s*<`),
		regexp.MustCompile(`<label[^>]*for="Password"[^>]*><span class="ir-field-label-inner">Passwort\s*<`),
	} {
		if !label.MatchString(page) {
			t.Errorf("no label matches %s in: %s", label, labelsOf(page))
		}
	}
}

// The login page's title was the app's name alone, so its tab and its history
// entry didn't say what it was, and its subtitle asked for a "Sign in" above a
// button that says "Log in".
func TestTheLoginPageNamesItself(t *testing.T) {
	title := regexp.MustCompile(`<title>(.*?)</title>`)
	for locale, want := range map[string]string{"en": "Log in | Iridium", "de": "Anmelden | Iridium"} {
		page := loginPageIn(t, locale)
		if got := title.FindStringSubmatch(page); got == nil || got[1] != want {
			t.Errorf("in %s the login page's title is %q, want %q", locale, got, want)
		}
	}
	if strings.Contains(loginPage(t), "Sign in") {
		t.Error(`the login page says "Sign in" as well as "Log in"`)
	}
}

// With scripts off, the login page's button did nothing, and the page didn't
// say why.
func TestTheLoginPageSaysThatItNeedsScripts(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "This page needs JavaScript. Turn it on in your browser to log in.",
		"ja": "このページにはJavaScriptが必要です。",
	} {
		shown := regexp.MustCompile(`(?s)<noscript>(.*?)</noscript>`).FindString(loginPageIn(t, locale))
		if !strings.Contains(shown, want) {
			t.Errorf("in %s, without scripts the login page says %q, want %q", locale, shown, want)
		}
	}
}

// labelsOf lists a page's labels, to say what a test found instead.
func labelsOf(page string) []string {
	return regexp.MustCompile(`<label[^>]*>.*?</label>`).FindAllString(page, -1)
}

// loginPage is the HTML of the example login page.
func loginPage(t *testing.T) string {
	t.Helper()
	return loginPageIn(t, "en")
}

// loginPageIn renders the login page in an app whose language is locale.
func loginPageIn(t *testing.T, locale string) string {
	t.Helper()
	defaults.RegisterDefaultViews()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	cfg := config.New()
	cfg.AppLocale = locale
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)

	login := UserLoginPage()
	login.Slug("/login")
	mux := http.NewServeMux()
	login.RegisterRoutes(wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, login.GetRoutePattern(), nil))
	if response.Code != http.StatusOK {
		t.Fatalf("login page: status %d", response.Code)
	}
	return response.Body.String()
}
