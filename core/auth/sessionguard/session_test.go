package sessionguard

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
)

// Sessions keep the user's ID as text; one written while IDs were numbers
// holds a uint, int or int64, read as its digits.
func TestSessionUserIDReadsTextAndOldNumericIDs(t *testing.T) {
	cases := []struct {
		value any
		want  string
		ok    bool
	}{
		{"7", "7", true},
		{"0b9c3f8e-6d1a-4c55-9a43-2f0d4b3c9e11", "0b9c3f8e-6d1a-4c55-9a43-2f0d4b3c9e11", true},
		{"auth0|5f1d2", "auth0|5f1d2", true},
		{"", "", false},
		{uint(7), "7", true},
		{int(7), "7", true},
		{int64(7), "7", true},
		{uint(0), "", false},
		{int(-1), "", false},
		{int64(-1), "", false},
		{float64(7), "", false},
		{nil, "", false},
	}
	for _, c := range cases {
		got, ok := sessionUserID(c.value)
		if got != c.want || ok != c.ok {
			t.Errorf("sessionUserID(%#v) = %q, %v; want %q, %v", c.value, got, ok, c.want, c.ok)
		}
	}
}

// A session naming no user ("", a model's unsaved ID, or 0 in a session
// written while IDs were numbers) is nobody's, even when the app's lookup
// answers for that ID.
func TestUserRefusesAnUnsavedUsersID(t *testing.T) {
	unsaved := &loginTestUser{id: ""}
	g := useApp(t, lookup{byID: func(string) (user.IUser, error) { return unsaved, nil }}, "test")
	for _, id := range []any{"", uint(0), int64(0)} {
		request := sealedSessionRequest(t, map[any]any{userIDKey: id, expiresAtKey: time.Now().Add(time.Hour).Unix()})
		if u, err := g.User(request); u != nil || err != nil {
			t.Fatalf("User() = (%v, %v) for a session with user_id %#v", u, err, id)
		}
	}
}

// A session written while user IDs were numbers keeps its user signed in.
func TestUserReadsASessionWithANumericUserID(t *testing.T) {
	g := useLoginUser(t, &loginTestUser{id: "7", identifier: "someone@example.com"}, "test")
	for _, id := range []any{uint(7), int(7), int64(7)} {
		request := sealedSessionRequest(t, map[any]any{userIDKey: id, expiresAtKey: time.Now().Add(time.Hour).Unix()})
		if u, err := g.User(request); err != nil || u == nil || u.GetID() != "7" {
			t.Fatalf("User() = (%v, %v) for a session with user_id %#v, want user 7", u, err, id)
		}
	}
}

// A session past its expiry, or without one, is nobody's.
func TestUserChecksTheSessionExpiry(t *testing.T) {
	g := useLoginUser(t, &loginTestUser{id: "7", identifier: "someone@example.com"}, "test")
	cases := []struct {
		name   string
		values map[any]any
		want   bool
	}{
		{"unexpired", map[any]any{userIDKey: "7", expiresAtKey: time.Now().Add(time.Hour).Unix()}, true},
		{"expired", map[any]any{userIDKey: "7", expiresAtKey: time.Now().Add(-time.Hour).Unix()}, false},
		{"no expiry", map[any]any{userIDKey: "7"}, false},
		{"anonymous", map[any]any{ctxkeys.FormBindingID: "draft"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u, err := g.User(sealedSessionRequest(t, c.values))
			if err != nil || (u != nil) != c.want {
				t.Fatalf("User() = (%v, %v), want signed in: %v", u, err, c.want)
			}
		})
	}
}

// A lookup that finds nothing without saying so (a nil *User, or another
// user) leaves the request a guest's; one that fails is the guard's error, so
// the request is answered with 500 rather than sent to sign in.
func TestUserTrustsOnlyTheUserTheSessionNames(t *testing.T) {
	failure := errors.New("database unavailable")
	cases := []struct {
		name    string
		find    func(string) (user.IUser, error)
		wantErr error
	}{
		{"typed nil", func(string) (user.IUser, error) { var none *loginTestUser; return none, nil }, nil},
		{"another user", func(string) (user.IUser, error) { return &loginTestUser{id: "8"}, nil }, nil},
		{"lookup error", func(string) (user.IUser, error) { return nil, failure }, failure},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := useApp(t, lookup{byID: c.find}, "test")
			request := sealedSessionRequest(t, map[any]any{userIDKey: "7", expiresAtKey: time.Now().Add(time.Hour).Unix()})
			u, err := g.User(request)
			if u != nil || !errors.Is(err, c.wantErr) {
				t.Fatalf("User() = (%v, %v), want no user and error %v", u, err, c.wantErr)
			}
		})
	}
}

// A cookie this app can't read (signed with another key, or damaged) is a
// guest's.
func TestUserTreatsAnUnreadableCookieAsAGuest(t *testing.T) {
	g := useLoginUser(t, &loginTestUser{id: "7"}, "test")
	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request.AddCookie(&http.Cookie{Name: apptest.Config().SessionCookieName(), Value: "signed-by-another-key"})
	if u, err := g.User(request); u != nil || err != nil {
		t.Fatalf("User() = (%v, %v) for an unreadable cookie, want a guest", u, err)
	}
}

// Signing in writes the user's ID as text, with when the session started and
// ends; signing out clears the cookie and sends the browser to the panel's
// login page.
func TestSignInAndOutWriteAndClearTheSession(t *testing.T) {
	account := &loginTestUser{id: "c0ffee", identifier: "ada@example.com"}
	g := useLoginUser(t, account, "test")

	in := httptest.NewRecorder()
	if err := g.SignIn(in, httptest.NewRequest(http.MethodGet, "/admin", nil), account); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	for _, c := range in.Result().Cookies() {
		request.AddCookie(c)
	}
	if u, err := g.User(request); err != nil || u == nil || u.GetID() != "c0ffee" {
		t.Fatalf("User() after SignIn = (%v, %v), want c0ffee", u, err)
	}

	out := httptest.NewRecorder()
	next, err := g.Logout(out, request, "/admin/")
	if err != nil || next != "/admin/login" {
		t.Fatalf("Logout = (%q, %v), want /admin/login", next, err)
	}
	cleared := out.Result().Cookies()
	if len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Fatalf("Logout set %v, want the session cookie expired", out.Header().Values("Set-Cookie"))
	}

	if err := g.SignIn(httptest.NewRecorder(), request, &loginTestUser{}); !errors.Is(err, guard.ErrNoID) {
		t.Fatalf("SignIn for an unsaved user: %v, want guard.ErrNoID", err)
	}
}

// The login page is asked to return to the page a guest asked for, unless
// that is the panel's home.
func TestLoginURLReturnsToThePageAsked(t *testing.T) {
	g := useLoginUser(t, &loginTestUser{id: "1"}, "test")
	cases := map[string]string{
		"":                     "/admin/login",
		"/admin":               "/admin/login",
		"/admin/":              "/admin/login",
		"/admin/orders?page=2": "/admin/login?return=%2Fadmin%2Forders%3Fpage%3D2",
	}
	for returnTo, want := range cases {
		if got := g.LoginURL(nil, "/admin", returnTo); got != want {
			t.Errorf("LoginURL(%q) = %q, want %q", returnTo, got, want)
		}
	}
}
