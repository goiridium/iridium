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
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/passwordreset"
	"github.com/iridiumgo/iridium/core/auth/totp"
	"github.com/iridiumgo/iridium/core/auth/user"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/panel"
)

// storedAccount is an account in the in-memory store the sign-in page tests
// use.
type storedAccount struct {
	id         uint
	email      string
	hash       string
	totpSecret string
}

func (a *storedAccount) GetID() uint                         { return a.id }
func (a *storedAccount) GetIdentifier() string               { return a.email }
func (a *storedAccount) GetPasswordHash() string             { return a.hash }
func (a *storedAccount) GetByID(id uint) (user.IUser, error) { return store.byID(id) }
func (a *storedAccount) GetByIdentifier(email string) (user.IUser, error) {
	return store.byEmail(email)
}
func (a *storedAccount) UpdatePasswordHash(hash string) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	a.hash = hash
	return nil
}
func (a *storedAccount) TwoFactorEnabled() bool { return a.totpSecret != "" }
func (a *storedAccount) GetTOTPSecret() string  { return a.totpSecret }

// storedAccounts is the registered user type: its lookups read the store.
type storedAccounts struct{}

func (storedAccounts) GetID() uint                                  { return 0 }
func (storedAccounts) GetIdentifier() string                        { return "" }
func (storedAccounts) GetPasswordHash() string                      { return "" }
func (storedAccounts) GetByID(id uint) (user.IUser, error)          { return store.byID(id) }
func (storedAccounts) GetByIdentifier(e string) (user.IUser, error) { return store.byEmail(e) }

type accountStore struct {
	mu       sync.Mutex
	accounts []*storedAccount
}

var store = &accountStore{}

func (s *accountStore) byID(id uint) (user.IUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.accounts {
		if a.id == id {
			return a, nil
		}
	}
	return nil, errors.New("no such account")
}

func (s *accountStore) byEmail(email string) (user.IUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.accounts {
		if strings.EqualFold(a.email, strings.TrimSpace(email)) {
			return a, nil
		}
	}
	return nil, errors.New("no such account")
}

func addAccount(t *testing.T, email, password, totpSecret string) *storedAccount {
	t.Helper()
	hash, err := ircontext.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	a := &storedAccount{id: uint(len(store.accounts) + 1), email: email, hash: hash, totpSecret: totpSecret}
	store.accounts = append(store.accounts, a)
	return a
}

// authBrowser serves sign-in pages in a panel at /auth and plays a browser
// against them, keeping its cookies between requests.
type authBrowser struct {
	t       *testing.T
	mux     *http.ServeMux
	cookies map[string]*http.Cookie
}

func newAuthBrowser(t *testing.T, appEnv string, pages ...page.IPage) *authBrowser {
	t.Helper()
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() {
		config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory
		store.mu.Lock()
		store.accounts = nil
		store.mu.Unlock()
	})
	user.RegisterType[storedAccounts]()
	usedCodes = totp.NewReplayGuard()

	cfg := config.NewIridiumConfig()
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = appEnv
	cfg.InternalLogLevel = "error"
	mux := http.NewServeMux()
	app := iridium.NewIridiumApp(cfg)
	app.RegisterPanels(panel.NewPanel(mux).ID("auth").Path("auth").StandalonePages(pages...)).Initialize(mux)
	return &authBrowser{t: t, mux: mux, cookies: map[string]*http.Cookie{}}
}

func (b *authBrowser) do(request *http.Request) *httptest.ResponseRecorder {
	request.RemoteAddr = "203.0.113.20:5000"
	for _, cookie := range b.cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	b.mux.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(b.cookies, cookie.Name)
		} else {
			b.cookies[cookie.Name] = cookie
		}
	}
	return recorder
}

func (b *authBrowser) get(path string) *httptest.ResponseRecorder {
	return b.do(httptest.NewRequest(http.MethodGet, path, nil))
}

// submit loads the page at path and submits its form with values, returning
// the submit's response.
func (b *authBrowser) submit(path string, values map[string]string) *httptest.ResponseRecorder {
	b.t.Helper()
	page := b.get(path)
	if page.Code != http.StatusOK {
		b.t.Fatalf("loading %s = %d", path, page.Code)
	}
	match := loginStateToken.FindStringSubmatch(page.Body.String())
	if match == nil {
		b.t.Fatalf("%s rendered no form state token", path)
	}
	touched := make([]string, 0, len(values))
	form := url.Values{}
	for name, value := range values {
		touched = append(touched, name)
		form.Set(name, value)
	}
	meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: touched})
	if err != nil {
		b.t.Fatal(err)
	}
	form.Set(stateFieldName, html.UnescapeString(match[1]+match[2]))
	form.Set(metaFieldName, string(meta))
	action := strings.SplitN(path, "?", 2)[0] + "/form/action"
	request := httptest.NewRequest(http.MethodPost, action, bytes.NewBufferString(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	return b.do(request)
}

var (
	stateFieldName = form.StateFieldName
	metaFieldName  = form.MetaFieldName
)

// session returns the values of the browser's auth session.
func (b *authBrowser) session() map[any]any {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, cookie := range b.cookies {
		request.AddCookie(cookie)
	}
	session, err := auth.Store.Get(request, config.Config.SessionCookieName())
	if err != nil {
		return nil
	}
	return session.Values
}

func (b *authBrowser) signedInAs() uint {
	id, _ := user.SessionUserID(b.session()["user_id"])
	return id
}

func TestSignUpPageCreatesTheAccountAndSignsItIn(t *testing.T) {
	var got SignUp
	signUp := NewSignUpPage(func(ctx *ctxForm.FormSubmit[SignUp], in SignUp) (user.IUser, error) {
		got = in
		return addAccount(t, in.Email, in.Password, ""), nil
	}).RedirectTo("/welcome")
	b := newAuthBrowser(t, "development", signUp)

	response := b.submit("/auth/sign-up", map[string]string{
		"Name": "Ada", "Email": "ada@example.com", "Password": "correct horse", "PasswordConfirmation": "correct horse",
	})
	if redirect := response.Header().Get("HX-Redirect"); redirect != "/auth/welcome" {
		t.Fatalf("after signing up: HX-Redirect %q, status %d", redirect, response.Code)
	}
	if got.Name != "Ada" || got.Email != "ada@example.com" || got.Password != "correct horse" {
		t.Fatalf("register was given %+v", got)
	}
	if b.signedInAs() != 1 {
		t.Fatal("the new account isn't signed in")
	}
}

func TestSignUpPageChecksTheFormBeforeRegistering(t *testing.T) {
	called := false
	b := newAuthBrowser(t, "development", NewSignUpPage(func(*ctxForm.FormSubmit[SignUp], SignUp) (user.IUser, error) {
		called = true
		return nil, nil
	}))
	for name, values := range map[string]map[string]string{
		"a mismatched confirmation": {"Name": "Ada", "Email": "ada@example.com", "Password": "correct horse", "PasswordConfirmation": "correct horsf"},
		"a short password":          {"Name": "Ada", "Email": "ada@example.com", "Password": "short", "PasswordConfirmation": "short"},
		"a malformed email":         {"Name": "Ada", "Email": "ada", "Password": "correct horse", "PasswordConfirmation": "correct horse"},
	} {
		b.submit("/auth/sign-up", values)
		if called {
			t.Fatalf("register ran for %s", name)
		}
	}
}

// An internal error from register (a database's message, say) must not
// reach the user, and must not sign anyone in.
func TestSignUpPageKeepsRegisterErrorsFromTheUser(t *testing.T) {
	b := newAuthBrowser(t, "development", NewSignUpPage(func(*ctxForm.FormSubmit[SignUp], SignUp) (user.IUser, error) {
		return nil, errors.New("pq: duplicate key value violates unique constraint users_email_key")
	}))
	response := b.submit("/auth/sign-up", map[string]string{
		"Name": "Ada", "Email": "ada@example.com", "Password": "correct horse", "PasswordConfirmation": "correct horse",
	})
	if strings.Contains(response.Body.String(), "pq:") || strings.Contains(response.Header().Get("HX-Trigger"), "pq:") {
		t.Fatal("register's internal error reached the user")
	}
	if response.Header().Get("HX-Redirect") != "" || b.signedInAs() != 0 {
		t.Fatal("a failed sign-up went on as if it succeeded")
	}
}

func TestSignUpWithoutAnAccountGoesToTheLoginNotice(t *testing.T) {
	b := newAuthBrowser(t, "development", NewSignUpPage(func(*ctxForm.FormSubmit[SignUp], SignUp) (user.IUser, error) {
		return nil, nil // the account must confirm its email first
	}), NewLoginPage())
	response := b.submit("/auth/sign-up", map[string]string{
		"Name": "Ada", "Email": "ada@example.com", "Password": "correct horse", "PasswordConfirmation": "correct horse",
	})
	redirect := response.Header().Get("HX-Redirect")
	if redirect != "/auth/login?status=account-created" || b.signedInAs() != 0 {
		t.Fatalf("HX-Redirect %q, signed in as %d", redirect, b.signedInAs())
	}
	if !strings.Contains(b.get(redirect).Body.String(), "data-login-notice") {
		t.Fatal("the login page showed no notice for a created account")
	}
}

func TestForgotPasswordSendsALinkOnlyForAnAccount(t *testing.T) {
	var sent []ResetRequest
	forgot := NewForgotPasswordPage(func(ctx *ctxForm.FormSubmit[ForgotPassword], req ResetRequest) error {
		sent = append(sent, req)
		return nil
	})
	b := newAuthBrowser(t, "development", forgot)
	ada := addAccount(t, "ada@example.com", "correct horse", "")

	known := b.submit("/auth/forgot-password", map[string]string{"Email": "Ada@example.com"})
	unknown := b.submit("/auth/forgot-password", map[string]string{"Email": "nobody@example.com"})
	if len(sent) != 1 {
		t.Fatalf("%d links sent, want 1 (for the account only)", len(sent))
	}
	if sent[0].User.GetID() != ada.id || sent[0].Path != "/auth/reset-password/"+sent[0].Token {
		t.Fatalf("the link: %+v", sent[0])
	}
	if account, err := passwordreset.Verify(sent[0].Token); err != nil || account.GetID() != ada.id {
		t.Fatalf("the link's token doesn't verify: %v", err)
	}
	if known.Code != unknown.Code || known.Header().Get("HX-Redirect") != unknown.Header().Get("HX-Redirect") {
		t.Fatalf("the answers differ: %d %q, %d %q", known.Code, known.Header().Get("HX-Redirect"), unknown.Code, unknown.Header().Get("HX-Redirect"))
	}
}

func TestForgotPasswordRequestsAreLimited(t *testing.T) {
	sent := 0
	b := newAuthBrowser(t, "production", NewForgotPasswordPage(func(*ctxForm.FormSubmit[ForgotPassword], ResetRequest) error {
		sent++
		return nil
	}))
	config.Config.LoginThrottle.MaxResetRequests = 2
	addAccount(t, "ada@example.com", "correct horse", "")
	for i := 0; i < 4; i++ {
		b.submit("/auth/forgot-password", map[string]string{"Email": "ada@example.com"})
	}
	if sent != 2 {
		t.Fatalf("%d links sent for one email, want MaxResetRequests (2)", sent)
	}
}

// The token travels in the link's path, which the form's action route keeps.
// Each link resets once, since the token is bound to the password it
// replaces.
func TestResetPasswordPageSetsTheNewPasswordOnce(t *testing.T) {
	b := newAuthBrowser(t, "development", NewResetPasswordPage(), NewLoginPage())
	ada := addAccount(t, "ada@example.com", "correct horse", "")
	token, err := passwordreset.NewToken(ada, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	path := "/auth/reset-password/" + token

	response := b.submit(path, map[string]string{"Password": "battery staple", "PasswordConfirmation": "battery staple"})
	if redirect := response.Header().Get("HX-Redirect"); redirect != "/auth/login?status=password-reset" {
		t.Fatalf("after resetting: HX-Redirect %q, status %d", redirect, response.Code)
	}
	if !ircontext.ComparePassword(ada.GetPasswordHash(), "battery staple") {
		t.Fatal("the new password wasn't stored")
	}

	b.submit(path, map[string]string{"Password": "another one", "PasswordConfirmation": "another one"})
	if !ircontext.ComparePassword(ada.GetPasswordHash(), "battery staple") {
		t.Fatal("a used link reset the password again")
	}
}

func TestResetPasswordRefusesABadToken(t *testing.T) {
	b := newAuthBrowser(t, "development", NewResetPasswordPage())
	ada := addAccount(t, "ada@example.com", "correct horse", "")
	before := ada.GetPasswordHash()
	response := b.submit("/auth/reset-password/1.9999999999.forged", map[string]string{"Password": "battery staple", "PasswordConfirmation": "battery staple"})
	if ada.GetPasswordHash() != before || response.Header().Get("HX-Redirect") != "" {
		t.Fatal("a forged token reset the password")
	}
}

// An account with two-factor sign-in must not be signed in by its password
// alone: the login page begins the sign-in and the two-factor page finishes
// it with the right code.
func TestTwoFactorAccountsNeedTheirCodeToSignIn(t *testing.T) {
	secret, _ := totp.GenerateSecret()
	b := newAuthBrowser(t, "development", NewLoginPage(), NewTwoFactorPage())
	ada := addAccount(t, "ada@example.com", "correct horse", secret)

	response := b.submit("/auth/login", map[string]string{"Email": "ada@example.com", "Password": "correct horse"})
	if redirect := response.Header().Get("HX-Redirect"); redirect != "/auth/two-factor" {
		t.Fatalf("after the password: HX-Redirect %q", redirect)
	}
	if b.signedInAs() != 0 {
		t.Fatal("the password alone signed a two-factor account in")
	}

	b.submit("/auth/two-factor", map[string]string{"Code": "000000"})
	if b.signedInAs() != 0 {
		t.Fatal("a wrong code signed the account in")
	}

	code, _ := totp.Code(secret, time.Now())
	response = b.submit("/auth/two-factor", map[string]string{"Code": code})
	if redirect := response.Header().Get("HX-Redirect"); redirect != "/auth" || b.signedInAs() != ada.id {
		t.Fatalf("the right code: HX-Redirect %q, signed in as %d", redirect, b.signedInAs())
	}
}

func TestTwoFactorPageSendsAnExpiredSignInBackToLogin(t *testing.T) {
	b := newAuthBrowser(t, "development", NewTwoFactorPage())
	response := b.submit("/auth/two-factor", map[string]string{"Code": "123456"})
	if redirect := response.Header().Get("HX-Redirect"); redirect != "/auth/login?status=sign-in-expired" {
		t.Fatalf("with no pending sign-in: HX-Redirect %q", redirect)
	}
}

func TestTwoFactorPageTakesAnAppsOwnCheck(t *testing.T) {
	b := newAuthBrowser(t, "development", NewLoginPage(), NewTwoFactorPage().
		Verify(func(_ *ctxForm.FormSubmit[TwoFactor], _ user.IUser, code string) (bool, error) {
			return code == "recovery-1", nil
		}))
	ada := addAccount(t, "ada@example.com", "correct horse", "JBSWY3DPEHPK3PXP")
	b.submit("/auth/login", map[string]string{"Email": "ada@example.com", "Password": "correct horse"})
	b.submit("/auth/two-factor", map[string]string{"Code": "recovery-1"})
	if b.signedInAs() != ada.id {
		t.Fatal("the app's own check didn't sign the account in")
	}
}

func TestLoginPageStepsCanBeReplaced(t *testing.T) {
	var succeeded user.IUser
	login := NewLoginPage().
		Authenticate(func(_ *ctxForm.FormSubmit[User], in User) (user.IUser, error) {
			if in.Password != "let me in" {
				return nil, ircontext.ErrInvalidCredentials
			}
			return store.byEmail(in.Email)
		}).
		OnSuccess(func(ctx *ctxForm.FormSubmit[User], u user.IUser) error {
			succeeded = u
			ctx.HardRedirect("/orders")
			return nil
		})
	failures := 0
	login.OnFailure(func(*ctxForm.FormSubmit[User], error) error { failures++; return nil })
	b := newAuthBrowser(t, "development", login)
	ada := addAccount(t, "ada@example.com", "correct horse", "")

	b.submit("/auth/login", map[string]string{"Email": "ada@example.com", "Password": "correct horse"})
	if failures != 1 || b.signedInAs() != 0 {
		t.Fatalf("the replaced check: %d failures, signed in as %d", failures, b.signedInAs())
	}
	response := b.submit("/auth/login", map[string]string{"Email": "ada@example.com", "Password": "let me in"})
	if response.Header().Get("HX-Redirect") != "/auth/orders" || succeeded == nil || b.signedInAs() != ada.id {
		t.Fatalf("the replaced success: HX-Redirect %q, signed in as %d", response.Header().Get("HX-Redirect"), b.signedInAs())
	}
}

func TestSignInCardShowsOnlyKnownNoticesAndTheLinksItIsGiven(t *testing.T) {
	b := newAuthBrowser(t, "development", NewLoginPage().Links(ForgotPasswordLink(), SignUpLink(), Link("Help", "https://help.example.com"), Link("Bad", "javascript://%0aalert(1)")))
	body := b.get("/auth/login?status=password-reset").Body.String()
	if !strings.Contains(body, "data-login-notice") {
		t.Error("a known status showed no notice")
	}
	for _, href := range []string{`href="/auth/forgot-password"`, `href="/auth/sign-up"`, `href="https://help.example.com"`} {
		if !strings.Contains(body, href) {
			t.Errorf("the card has no %s", href)
		}
	}
	if strings.Contains(body, `href="javascript`) {
		t.Error("the card rendered a javascript: link")
	}
	if strings.Contains(b.get("/auth/login?status=%3Cscript%3E").Body.String(), "data-login-notice") {
		t.Error("an unknown status showed a notice")
	}
}

// Replacing the password check must not remove its limits: guesses through
// an app's own Authenticate are counted and refused like the default's.
func TestAReplacedLoginCheckIsStillLimited(t *testing.T) {
	calls := 0
	login := NewLoginPage().Authenticate(func(*ctxForm.FormSubmit[User], User) (user.IUser, error) {
		calls++
		return nil, ircontext.ErrInvalidCredentials
	})
	b := newAuthBrowser(t, "production", login)
	config.Config.LoginThrottle.MaxFailures = 2
	for i := 0; i < 4; i++ {
		b.submit("/auth/login", map[string]string{"Email": "ada@example.com", "Password": "guess"})
	}
	if calls != 2 {
		t.Fatalf("the replaced check ran %d times, want MaxFailures (2)", calls)
	}
}

func TestSignUpsAreLimitedPerAddress(t *testing.T) {
	calls := 0
	b := newAuthBrowser(t, "production", NewSignUpPage(func(*ctxForm.FormSubmit[SignUp], SignUp) (user.IUser, error) {
		calls++
		return nil, ctxHaltless
	}))
	config.Config.LoginThrottle.MaxSignUpsPerAddress = 2
	for i := 0; i < 4; i++ {
		b.submit("/auth/sign-up", map[string]string{
			"Name": "Ada", "Email": "ada@example.com", "Password": "correct horse", "PasswordConfirmation": "correct horse",
		})
	}
	if calls != 2 {
		t.Fatalf("register ran %d times from one address, want MaxSignUpsPerAddress (2)", calls)
	}
}

var ctxHaltless = errors.New("refused")

// Only an existing account reaches send, so a failing send must answer like
// an unknown email, or the failure shows that the account exists.
func TestAFailedSendAnswersLikeAnUnknownEmail(t *testing.T) {
	b := newAuthBrowser(t, "development", NewForgotPasswordPage(func(*ctxForm.FormSubmit[ForgotPassword], ResetRequest) error {
		return errors.New("smtp: connection refused")
	}))
	addAccount(t, "ada@example.com", "correct horse", "")
	known := b.submit("/auth/forgot-password", map[string]string{"Email": "ada@example.com"})
	unknown := b.submit("/auth/forgot-password", map[string]string{"Email": "nobody@example.com"})
	strip := func(r *httptest.ResponseRecorder) string {
		return regexpStateNoise.ReplaceAllString(r.Body.String(), "")
	}
	if known.Code != unknown.Code || strip(known) != strip(unknown) || strings.Contains(known.Body.String(), "smtp") {
		t.Fatalf("a failed send answered differently: %d vs %d", known.Code, unknown.Code)
	}
}

var regexpStateNoise = regexp.MustCompile(`(value|data-iridium-state-[a-z]+|id|feid|for|aria-[a-z]+|hx-post|x-data|data-[a-z-]+)="[^"]*"|iridium-[0-9a-f]+`)

func TestResetLinksAreLimitedPerAddressAndKeptOutOfReferrers(t *testing.T) {
	calls := 0
	b := newAuthBrowser(t, "production", NewResetPasswordPage().Reset(func(*ctxForm.FormSubmit[ResetPassword], ResetPassword) error {
		calls++
		return ErrResetTokenInvalid
	}))
	config.Config.LoginThrottle.MaxFailuresPerAddress = 2
	page := b.get("/auth/reset-password/some-token")
	if page.Header().Get("Referrer-Policy") != "no-referrer" || page.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("the reset page's headers: Referrer-Policy %q, Cache-Control %q", page.Header().Get("Referrer-Policy"), page.Header().Get("Cache-Control"))
	}
	for i := 0; i < 4; i++ {
		b.submit("/auth/reset-password/some-token", map[string]string{"Password": "battery staple", "PasswordConfirmation": "battery staple"})
	}
	if calls != 2 {
		t.Fatalf("refused links were tried %d times from one address, want MaxFailuresPerAddress (2)", calls)
	}
}

func TestSignInPagesAreNotCached(t *testing.T) {
	b := newAuthBrowser(t, "development", NewLoginPage(), NewTwoFactorPage(), NewForgotPasswordPage(func(*ctxForm.FormSubmit[ForgotPassword], ResetRequest) error { return nil }),
		NewSignUpPage(func(*ctxForm.FormSubmit[SignUp], SignUp) (user.IUser, error) { return nil, nil }))
	for _, path := range []string{"/auth/login", "/auth/two-factor", "/auth/forgot-password", "/auth/sign-up"} {
		if got := b.get(path).Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control %q", path, got)
		}
	}
}

// An authenticator code stays valid for its window: one seen over a
// shoulder must not sign in a second time.
func TestATwoFactorCodeWorksOnce(t *testing.T) {
	secret, _ := totp.GenerateSecret()
	b := newAuthBrowser(t, "development", NewLoginPage(), NewTwoFactorPage())
	ada := addAccount(t, "ada@example.com", "correct horse", secret)
	code, _ := totp.Code(secret, time.Now())

	b.submit("/auth/login", map[string]string{"Email": "ada@example.com", "Password": "correct horse"})
	b.submit("/auth/two-factor", map[string]string{"Code": code})
	if b.signedInAs() != ada.id {
		t.Fatal("the code didn't sign in the first time")
	}

	other := &authBrowser{t: t, mux: b.mux, cookies: map[string]*http.Cookie{}}
	other.submit("/auth/login", map[string]string{"Email": "ada@example.com", "Password": "correct horse"})
	other.submit("/auth/two-factor", map[string]string{"Code": code})
	if other.signedInAs() != 0 {
		t.Fatal("a code used once signed in again")
	}
}
