package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	corecontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

type rvSec2User struct{ id uint }

func (u *rvSec2User) GetID() uint                             { return u.id }
func (u *rvSec2User) GetIdentifier() string                   { return "someone" }
func (u *rvSec2User) GetPasswordHash() string                 { return "" }
func (u *rvSec2User) GetByIdentifier(string) (user.IUser, error) { return u, nil }

// GetByID behaves like a lookup for a deleted account that reports no error.
func (u *rvSec2User) GetByID(uint) (user.IUser, error) { return nil, nil }

type rvSec2LiveUser struct{ rvSec2User }

func (u *rvSec2LiveUser) GetByID(id uint) (user.IUser, error) { return &rvSec2LiveUser{rvSec2User{id: id}}, nil }

func rvSec2Setup(t *testing.T) {
	t.Helper()
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory })
	config.Config = config.NewIridiumConfig()
	auth.Store = sessions.NewCookieStore([]byte(strings.Repeat("k", 32)), []byte(strings.Repeat("e", 32)))
}

// rvSec2SessionCookie seals an auth session with the given values.
func rvSec2SessionCookie(t *testing.T, values map[any]any) *http.Cookie {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	session, err := auth.Store.New(request, ctxkeys.AuthSessionID)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range values {
		session.Values[k] = v
	}
	if err := session.Save(request, recorder); err != nil {
		t.Fatal(err)
	}
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == ctxkeys.AuthSessionID {
			return cookie
		}
	}
	t.Fatal("no auth cookie")
	return nil
}

// Reviewer probe: ErrorPages hands the handler a writer without http.Flusher,
// so the SSE handler (network/sse/sse.go:169) answers "streaming unsupported".
func TestReviewerErrorPagesHidesFlusher(t *testing.T) {
	var flushable bool
	handler := ErrorPages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, flushable = w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequest(http.MethodGet, "/sse", nil)
	request.Header.Set("Accept", "text/event-stream")
	handler.ServeHTTP(httptest.NewRecorder(), request)
	t.Logf("handler behind ErrorPages can flush: %t", flushable)
	if !flushable {
		t.Fatal("ErrorPages hides http.Flusher from the handler: SSE cannot stream behind it")
	}
}

// Reviewer probe: a GetByID that returns (nil, nil) for a deleted account.
func TestReviewerRequireUserAccountRefusesAMissingUser(t *testing.T) {
	rvSec2Setup(t)
	user.UserFactory = func() user.IUser { return &rvSec2User{} }
	cookie := rvSec2SessionCookie(t, map[any]any{"user_id": uint(7), "expires_at": time.Now().Add(time.Hour).Unix()})
	reached := false
	handler := RequireUserAccount(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	t.Logf("status %d, protected handler reached: %t", recorder.Code, reached)
	if reached {
		t.Fatal("a session whose user no longer exists reached a protected route")
	}
}

// Reviewer probe: ctx.User() outside RequireUserAccount ignores expires_at.
func TestReviewerContextUserRefusesAnExpiredSession(t *testing.T) {
	rvSec2Setup(t)
	user.UserFactory = func() user.IUser { return &rvSec2LiveUser{} }
	cookie := rvSec2SessionCookie(t, map[any]any{"user_id": uint(7), "expires_at": time.Now().Add(-time.Hour).Unix()})
	request := httptest.NewRequest(http.MethodGet, "/public", nil)
	request.AddCookie(cookie)
	ctx := corecontext.NewContext(request, httptest.NewRecorder())
	u, ok := ctx.User()
	t.Logf("expired session resolves to user: ok=%t user=%v", ok, u)
	if ok {
		t.Fatal("an expired session still resolves to its user")
	}
}

// Reviewer probe: RemoveTrailingSlash in front of the mux (where it is meant to
// normalise every path) turns "//evil.example/" into a protocol-relative
// Location. A request line "GET //evil.example/ HTTP/1.1" arrives with this
// URL.Path: the server does not parse an authority out of a request-URI.
func TestReviewerRemoveTrailingSlashStaysOnSite(t *testing.T) {
	for _, target := range []string{"//evil.example/", "/%2Fevil.example/", "/\\evil.example/"} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.URL.Path = target
		if target == "/%2Fevil.example/" {
			request.URL.Path = "//evil.example/"
			request.URL.RawPath = target
		}
		recorder := httptest.NewRecorder()
		RemoveTrailingSlash(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(recorder, request)
		location := recorder.Header().Get("Location")
		t.Logf("path %q → %d Location %q", target, recorder.Code, location)
		if strings.HasPrefix(location, "//") || strings.HasPrefix(location, "/\\") {
			t.Errorf("path %q redirects off-site: Location %q", target, location)
		}
	}
}

// Reviewer probe: with CookiePath set, the CSRF cookie and its deletion use
// different paths, so the rotation on login/logout deletes nothing.
func TestReviewerCSRFCookieDeletionMatchesItsPath(t *testing.T) {
	rvSec2Setup(t)
	config.Config.CookiePath = "/admin"
	recorder := httptest.NewRecorder()
	CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).
		ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin", nil))
	setPath := ""
	for _, c := range recorder.Result().Cookies() {
		if c.Name == string(ctxkeys.CSRF) {
			setPath = c.Path
		}
	}
	deleteRecorder := httptest.NewRecorder()
	ctx := corecontext.NewContext(httptest.NewRequest(http.MethodPost, "/admin/login", nil), deleteRecorder)
	ctx.DestroyCSRFToken()
	deletePath := ""
	for _, c := range deleteRecorder.Result().Cookies() {
		if c.Name == string(ctxkeys.CSRF) {
			deletePath = c.Path
		}
	}
	t.Logf("csrf cookie set with Path=%q, deleted with Path=%q", setPath, deletePath)
	if setPath != deletePath {
		t.Fatal("the CSRF cookie deletion does not match the cookie it should delete")
	}
}
