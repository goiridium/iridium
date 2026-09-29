package example

import (
	"bytes"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/core/panel"
)

// noAccounts is a user type with no accounts: every sign-in fails.
type noAccounts struct{}

func (noAccounts) GetID() uint                                { return 0 }
func (noAccounts) GetIdentifier() string                      { return "" }
func (noAccounts) GetPasswordHash() string                    { return "" }
func (noAccounts) GetByID(uint) (user.IUser, error)           { return nil, errors.New("no accounts") }
func (noAccounts) GetByIdentifier(string) (user.IUser, error) { return nil, errors.New("no accounts") }

var loginStateToken = regexp.MustCompile(`name="` + form.StateFieldName + `"[^>]*value="([^"]*)"|value="([^"]*)"[^>]*name="` + form.StateFieldName + `"`)

// loginHarness serves the example login page the way a production app does,
// with DefaultConfig's limits adjusted by the test.
type loginHarness struct {
	t    *testing.T
	mux  *http.ServeMux
	path string
}

func newLoginHarness(t *testing.T, panelPath string, limits func(*IPRateLimiterConfig)) *loginHarness {
	t.Helper()
	previousConfig, previousStore, previousFactory, previousLimits := config.Config, auth.Store, user.UserFactory, DefaultConfig
	t.Cleanup(func() {
		config.Config, auth.Store, user.UserFactory, DefaultConfig = previousConfig, previousStore, previousFactory, previousLimits
	})
	limits(&DefaultConfig)
	user.RegisterType[noAccounts]()

	cfg := config.NewIridiumConfig()
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = "production"
	cfg.InternalLogLevel = "error"
	mux := http.NewServeMux()
	app := iridium.NewIridiumApp(cfg)
	app.RegisterPanels(panel.NewPanel(mux).ID(panelPath).Path(panelPath).StandalonePages(UserLoginPage())).Initialize(mux)
	return &loginHarness{t: t, mux: mux, path: "/" + panelPath + "/login"}
}

func (h *loginHarness) serve(request *http.Request, remoteAddr string) *httptest.ResponseRecorder {
	request.RemoteAddr = remoteAddr
	recorder := httptest.NewRecorder()
	h.mux.ServeHTTP(recorder, request)
	return recorder
}

// get loads the login page from remoteAddr.
func (h *loginHarness) get(remoteAddr string) *httptest.ResponseRecorder {
	return h.serve(httptest.NewRequest(http.MethodGet, h.path, nil), remoteAddr)
}

// signIn loads the login page and submits it with the given credentials, as a
// browser does, returning the submit's response (or the page load's, when it
// was refused).
func (h *loginHarness) signIn(remoteAddr, email, password string) *httptest.ResponseRecorder {
	h.t.Helper()
	if page := h.get(remoteAddr); page.Code != http.StatusOK {
		return page
	}
	return h.serve(h.submission(remoteAddr, email, password), remoteAddr)
}

// lookups counts the sign-ins that reached a password check.
var lookups atomic.Int32

// countedAccounts is a user type with no accounts that counts lookups.
type countedAccounts struct{ noAccounts }

func (countedAccounts) GetByIdentifier(string) (user.IUser, error) {
	lookups.Add(1)
	return nil, errors.New("no accounts")
}

// submission loads the login page and returns the sign-in request its form
// would send, for the test to send when it chooses.
func (h *loginHarness) submission(remoteAddr, email, password string) *http.Request {
	h.t.Helper()
	page := h.get(remoteAddr)
	if page.Code != http.StatusOK {
		h.t.Fatalf("loading the login page = %d", page.Code)
	}
	match := loginStateToken.FindStringSubmatch(page.Body.String())
	if match == nil {
		h.t.Fatal("the login page rendered no form state token")
	}
	meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: []string{"Email", "Password"}})
	if err != nil {
		h.t.Fatal(err)
	}
	values := url.Values{
		form.StateFieldName: {html.UnescapeString(match[1] + match[2])},
		form.MetaFieldName:  {string(meta)},
		"Email":             {email},
		"Password":          {password},
	}
	request := httptest.NewRequest(http.MethodPost, h.path+"/form/action", bytes.NewBufferString(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	for _, cookie := range (&http.Response{Header: page.Header()}).Cookies() {
		request.AddCookie(cookie)
	}
	request.RemoteAddr = remoteAddr
	return request
}

// A password check takes about a second, so sign-ins sent at the same time
// all used to pass the limiter before the first failure was counted: an
// attacker got as many guesses per block as requests it could hold open.
// An attempt now counts from the moment it starts.
func TestLoginLimiterCountsSignInsInProgress(t *testing.T) {
	h := newLoginHarness(t, "limit-parallel", func(limits *IPRateLimiterConfig) { limits.MaxAttempts = 3 })
	user.RegisterType[countedAccounts]()
	lookups.Store(0)
	const client = "203.0.113.8:4100"

	requests := make([]*http.Request, 12)
	for i := range requests {
		requests[i] = h.submission(client, "ada@example.com", "guess")
	}
	var wg sync.WaitGroup
	for _, request := range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.mux.ServeHTTP(httptest.NewRecorder(), request)
		}()
	}
	wg.Wait()

	if got := lookups.Load(); got > 3 {
		t.Fatalf("%d of 12 parallel sign-ins reached a password check, want at most MaxAttempts (3)", got)
	}
	if got := h.get(client).Code; got != http.StatusTooManyRequests {
		t.Fatalf("after the parallel failures the address got %d, want 429", got)
	}
}

// Loading the login page, and the requests its form makes, are not sign-in
// attempts: a visitor who reloads the page must not lock themselves out. Only
// failed sign-ins count towards the limit, per client address.
func TestLoginLimiterCountsFailedSignInsOnly(t *testing.T) {
	h := newLoginHarness(t, "limit-count", func(limits *IPRateLimiterConfig) { limits.MaxAttempts = 3 })
	const client = "203.0.113.7:4100"

	for load := 1; load <= 6; load++ {
		if got := h.get(client).Code; got != http.StatusOK {
			t.Fatalf("page load %d from one address = %d, want 200", load, got)
		}
	}
	for attempt := 1; attempt <= 3; attempt++ {
		if got := h.signIn(client, "ada@example.com", "wrong password").Code; got >= http.StatusBadRequest {
			t.Fatalf("failed sign-in %d = %d, want it answered", attempt, got)
		}
	}
	if got := h.get(client).Code; got != http.StatusTooManyRequests {
		t.Fatalf("after 3 failed sign-ins the address got %d, want 429", got)
	}
	if got := h.get("198.51.100.9:4100").Code; got != http.StatusOK {
		t.Fatalf("another address got %d after the first was blocked, want 200", got)
	}
}
