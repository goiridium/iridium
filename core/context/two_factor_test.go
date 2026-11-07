package context

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
)

func newCtx(r *http.Request, w http.ResponseWriter) *Context {
	c := NewContext(r, w)
	return &c
}

// followUp returns a request carrying the cookies response set, as the
// browser's next request would.
func followUp(response *httptest.ResponseRecorder) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/admin/two-factor", nil)
	for _, cookie := range response.Result().Cookies() {
		if cookie.MaxAge >= 0 {
			request.AddCookie(cookie)
		}
	}
	return request
}

func pendingSignIn(t *testing.T, account *loginTestUser) *http.Request {
	t.Helper()
	response := httptest.NewRecorder()
	if err := newCtx(httptest.NewRequest(http.MethodPost, "/admin/login", nil), response).BeginTwoFactor(account); err != nil {
		t.Fatal(err)
	}
	return followUp(response)
}

// A sign-in waiting for its second factor must not be a signed-in session:
// RequireUserAccount and ctx.User look for user_id, which it must not have.
func TestBeginTwoFactorDoesNotSignIn(t *testing.T) {
	account := &loginTestUser{id: 7, identifier: "ada@example.com"}
	useSessionTestStore(t, func() user.IUser { return account })

	ctx := newCtx(pendingSignIn(t, account), httptest.NewRecorder())
	if u, ok := ctx.User(); ok {
		t.Fatalf("a pending second factor counts as signed in as %v", u)
	}
	if u, err := ctx.PendingTwoFactorUser(); err != nil || u.GetID() != 7 {
		t.Fatalf("PendingTwoFactorUser = %v, %v", u, err)
	}
}

func TestCompleteTwoFactorSignsInOnlyWithTheRightCode(t *testing.T) {
	account := &loginTestUser{id: 7, identifier: "ada@example.com"}
	useSessionTestStore(t, func() user.IUser { return account })
	config.Config.AppEnv = "development"
	request := pendingSignIn(t, account)

	wrong := httptest.NewRecorder()
	if _, err := newCtx(request, wrong).CompleteTwoFactor(func(user.IUser) (bool, error) { return false, nil }); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("a wrong code: %v", err)
	}
	if len(wrong.Result().Cookies()) != 0 {
		t.Fatal("a wrong code changed the session")
	}

	right := httptest.NewRecorder()
	if u, err := newCtx(request, right).CompleteTwoFactor(func(user.IUser) (bool, error) { return true, nil }); err != nil || u.GetID() != 7 {
		t.Fatalf("the right code: %v, %v", u, err)
	}
	next := newCtx(followUp(right), httptest.NewRecorder())
	if u, ok := next.User(); !ok || u.GetID() != 7 {
		t.Fatal("the right code didn't sign the account in")
	}
	if _, err := next.PendingTwoFactorUser(); !errors.Is(err, ErrNoPendingSignIn) {
		t.Fatalf("the sign-in still waits for a second factor after completing: %v", err)
	}
}

func TestAnExpiredPendingSignInIsRefused(t *testing.T) {
	account := &loginTestUser{id: 7}
	useSessionTestStore(t, func() user.IUser { return account })
	request := sealedSessionRequest(t, map[any]any{
		pendingUserKey:    uint(7),
		pendingExpiresKey: time.Now().Add(-time.Second).Unix(),
	})
	called := false
	_, err := newCtx(request, httptest.NewRecorder()).CompleteTwoFactor(func(user.IUser) (bool, error) { called = true; return true, nil })
	if !errors.Is(err, ErrNoPendingSignIn) || called {
		t.Fatalf("an expired pending sign-in: %v (verify called: %v)", err, called)
	}
}

// A six-digit code can be guessed if guesses are free: past the limit the
// account's checks are refused before the code is looked at, even with the
// right one.
func TestSecondFactorGuessesAreLimitedPerAccount(t *testing.T) {
	account := &loginTestUser{id: 7}
	useSessionTestStore(t, func() user.IUser { return account })
	config.Config.LoginThrottle = config.LoginThrottle{MaxSecondFactorFailures: 3}

	for i := 0; i < 3; i++ {
		request := pendingSignIn(t, account)
		request.RemoteAddr = "203.0.113.9:1000"
		if _, err := newCtx(request, httptest.NewRecorder()).CompleteTwoFactor(func(user.IUser) (bool, error) { return false, nil }); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("guess %d: %v", i+1, err)
		}
	}
	called := false
	request := pendingSignIn(t, account)
	request.RemoteAddr = "198.51.100.4:2000" // another address doesn't help
	_, err := newCtx(request, httptest.NewRecorder()).CompleteTwoFactor(func(user.IUser) (bool, error) { called = true; return true, nil })
	if !errors.Is(err, ErrTooManyAttempts) || called {
		t.Fatalf("past the limit: %v (verify called: %v)", err, called)
	}
}

func TestPasswordResetRequestsAreLimitedPerIdentifier(t *testing.T) {
	useSessionTestStore(t, nil)
	config.Config.LoginThrottle = config.LoginThrottle{MaxResetRequests: 2}
	ctx := newCtx(httptest.NewRequest(http.MethodPost, "/admin/forgot-password", nil), httptest.NewRecorder())
	for i := 0; i < 2; i++ {
		if !ctx.AllowPasswordResetRequest("Ada@example.com ") {
			t.Fatalf("request %d was refused", i+1)
		}
	}
	if ctx.AllowPasswordResetRequest("ada@example.com") {
		t.Fatal("a third request for the same identifier was allowed")
	}
	if !ctx.AllowPasswordResetRequest("grace@example.com") {
		t.Fatal("another identifier was refused")
	}
}

func TestStartUserSessionRefusesNobody(t *testing.T) {
	useSessionTestStore(t, nil)
	ctx := newCtx(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder())
	if err := ctx.StartUserSession(&loginTestUser{id: 0}); err == nil {
		t.Fatal("StartUserSession signed in user 0")
	}
	var none *loginTestUser
	if err := ctx.StartUserSession(none); err == nil {
		t.Fatal("StartUserSession signed in a nil user")
	}
}

func TestLimitSignInCountsAnAppsOwnCheck(t *testing.T) {
	useSessionTestStore(t, nil)
	config.Config.LoginThrottle = config.LoginThrottle{MaxFailures: 2}
	calls := 0
	check := func() (user.IUser, error) { calls++; return nil, ErrInvalidCredentials }
	for i := 0; i < 3; i++ {
		_, err := newCtx(httptest.NewRequest(http.MethodPost, "/admin/login", nil), httptest.NewRecorder()).LimitSignIn("ada@example.com", check)
		if i == 2 && !errors.Is(err, ErrTooManyAttempts) {
			t.Fatalf("past the limit: %v", err)
		}
	}
	if calls != 2 {
		t.Fatalf("the check ran %d times, want 2", calls)
	}
	// A check that finds nobody without saying so is a failure, not a sign-in.
	useSessionTestStore(t, nil)
	if _, err := newCtx(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()).LimitSignIn("x", func() (user.IUser, error) { return nil, nil }); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("a nil account: %v", err)
	}
}
