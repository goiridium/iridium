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

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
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
// with the given sign-in limits.
type loginHarness struct {
	t    *testing.T
	mux  *http.ServeMux
	path string
}

func newLoginHarness(t *testing.T, panelPath string, limits config.LoginThrottle) *loginHarness {
	t.Helper()
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() {
		config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory
	})
	user.RegisterType[noAccounts]()

	cfg := config.NewIridiumConfig()
	cfg.LoginThrottle = limits
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = config.EnvProduction
	cfg.InternalLogLevel = config.LogLevelError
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

// The login page has no limiter of its own: LoginUser's (config
// LoginThrottle) counts each sign-in from the moment it starts, so parallel
// guesses don't all reach a password check before the first failure counts.
func TestLoginPageSignInsAreThrottled(t *testing.T) {
	h := newLoginHarness(t, "limit-parallel", config.LoginThrottle{MaxFailures: 3})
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

	if got := lookups.Load(); got != 3 {
		t.Fatalf("%d of 12 parallel sign-ins reached an account lookup, want MaxFailures (3)", got)
	}
	if got := h.get(client).Code; got != http.StatusOK {
		t.Fatalf("loading the login page after the failures = %d, want 200", got)
	}
	h.signIn("198.51.100.9:4100", "ada@example.com", "guess")
	if got := lookups.Load(); got != 4 {
		t.Fatalf("a sign-in from another address was refused (%d lookups, want 4)", got)
	}
}
