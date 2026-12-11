package ctxbase

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/gorilla/sessions"
)

// useSessionTestStore installs a cookie store, config and user type for the
// test and restores the previous ones afterwards.
func useSessionTestStore(t *testing.T, factory func() user.IUser) {
	t.Helper()
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory })
	config.Config = config.New()
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	user.UserFactory = factory
}

// sealedSessionRequest returns a request carrying an auth session cookie with
// the given values, sealed by the current store.
func sealedSessionRequest(t *testing.T, values map[any]any) *http.Request {
	t.Helper()
	seal := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	session, err := auth.Store.New(seal, config.Config.SessionCookieName())
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range values {
		session.Values[key] = value
	}
	if err := session.Save(seal, recorder); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/public", nil)
	for _, cookie := range recorder.Result().Cookies() {
		request.AddCookie(cookie)
	}
	return request
}

// A session naming no user ("", a model's unsaved ID, or 0 in a session
// written while IDs were numbers) is nobody's, even when the app's lookup
// answers for that ID.
func TestUserRefusesAnUnsavedUsersID(t *testing.T) {
	unsaved := &loginTestUser{id: "", identifier: "unsaved@example.com"}
	useSessionTestStore(t, func() user.IUser { return unsaved })
	for _, id := range []any{"", uint(0), int64(0)} {
		request := sealedSessionRequest(t, map[any]any{"user_id": id, "expires_at": time.Now().Add(time.Hour).Unix()})
		ctx := NewContext(request, httptest.NewRecorder())
		if u, ok := ctx.User(); ok || u != nil {
			t.Fatalf("User() = (%v, %v) for a session with user_id %#v", u, ok, id)
		}
	}
}

// A session written while user IDs were numbers keeps its user signed in:
// the number is read as the ID's digits.
func TestUserReadsASessionWithANumericUserID(t *testing.T) {
	account := &loginTestUser{id: "7", identifier: "someone@example.com"}
	useSessionTestStore(t, func() user.IUser { return account })
	for _, id := range []any{uint(7), int(7), int64(7)} {
		request := sealedSessionRequest(t, map[any]any{"user_id": id, "expires_at": time.Now().Add(time.Hour).Unix()})
		ctx := NewContext(request, httptest.NewRecorder())
		if u, ok := ctx.User(); !ok || u.GetID() != "7" {
			t.Fatalf("User() = (%v, %v) for a session with user_id %#v, want user 7", u, ok, id)
		}
	}
}

// A route without the auth middleware (a public page, the SSE stream) asks
// ctx.User() who the request's user is; an expired session must not answer.
func TestUserChecksTheSessionExpiry(t *testing.T) {
	account := &loginTestUser{id: "7", identifier: "someone@example.com"}
	useSessionTestStore(t, func() user.IUser { return account })

	cases := []struct {
		name   string
		values map[any]any
		want   bool
	}{
		{"unexpired", map[any]any{"user_id": "7", "expires_at": time.Now().Add(time.Hour).Unix()}, true},
		{"expired", map[any]any{"user_id": "7", "expires_at": time.Now().Add(-time.Hour).Unix()}, false},
		{"no expiry", map[any]any{"user_id": "7"}, false},
		{"anonymous", map[any]any{ctxkeys.FormBindingID: "draft"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := NewContext(sealedSessionRequest(t, c.values), httptest.NewRecorder())
			u, ok := ctx.User()
			if ok != c.want || (u != nil) != c.want {
				t.Fatalf("User() = (%v, %v), want signed in: %v", u, ok, c.want)
			}
		})
	}
}
