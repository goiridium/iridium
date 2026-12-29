package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/routes"
)

// browser carries one browser's cookies from response to request.
type browser struct {
	t       *testing.T
	cookies map[string]*http.Cookie
	token   string
	// background marks its requests as those a page makes by itself.
	background bool
}

func newBrowser(t *testing.T) *browser {
	return &browser{t: t, cookies: map[string]*http.Cookie{}}
}

// seen is what the handler behind CSRF saw of a request.
type seen struct {
	reached bool
	owner   string
	binding string
	anonID  string
	user    user.IUser
	// sessionEnded is what a login page is told (ctxkeys.SessionEnded).
	sessionEnded bool
}

func (b *browser) send(handler http.Handler, method string) (*httptest.ResponseRecorder, *http.Request) {
	b.t.Helper()
	return b.visit(handler, method, "/admin/orders")
}

func (b *browser) visit(handler http.Handler, method, path string) (*httptest.ResponseRecorder, *http.Request) {
	b.t.Helper()
	request := httptest.NewRequest(method, "http://localhost"+path, nil)
	for _, c := range b.cookies {
		request.AddCookie(c)
	}
	if method != http.MethodGet {
		request.Header.Set("X-CSRF-Token", b.token)
	}
	if b.background {
		request.Header.Set(routes.BackgroundHeader, "true")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	for _, c := range response.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c
		}
	}
	if token := response.Header().Get("X-CSRF-Token"); token != "" {
		b.token = token
	}
	return response, request
}

// csrfApp is CSRF in front of a handler that records what it saw, with an
// app guard that answers as the test says.
func csrfApp(t *testing.T, g *outsideGuard) (http.Handler, *seen) {
	t.Helper()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	apptest.Config().Guard = g
	got := &seen{}
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		*got = seen{reached: true}
		got.owner, _ = r.Context().Value(ctxkeys.BrowserOwner).(string)
		got.binding = ctx.GetFormBindingID()
		got.user, _ = ctx.User()
		if c, err := r.Cookie(apptest.Config().AnonCookieName()); err == nil {
			got.anonID = c.Value
		}
	}))
	return handler, got
}

func triggers(response *httptest.ResponseRecorder) string {
	return response.Header().Get("HX-Trigger")
}

// Iridium's state in a browser belongs to whoever the guard names. When that
// changes (a user signing in or out on the site Iridium shares its sign-in
// with), the token and form binding are issued again, the anonymous ID goes,
// and the page is asked to clear the tables' saved state; while it holds,
// nothing changes.
func TestCSRFStartsTheBrowserOverWhenItsUserChanges(t *testing.T) {
	g := &outsideGuard{}
	handler, got := csrfApp(t, g)
	b := newBrowser(t)

	b.send(handler, http.MethodGet)
	guestToken, guestBinding := b.token, got.binding
	if guestToken == "" || guestBinding == "" || got.owner != "" {
		t.Fatalf("a guest's first request: token %q, binding %q, owner %q", guestToken, guestBinding, got.owner)
	}
	b.cookies[apptest.Config().AnonCookieName()] = &http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "guest-anon-id"}

	g.user = &account{id: "sub-7"}
	g.asked = 0
	response, _ := b.send(handler, http.MethodGet)
	if b.token == guestToken || got.binding == guestBinding {
		t.Fatalf("signing in elsewhere kept the token (%v) or the form binding (%v)", b.token == guestToken, got.binding == guestBinding)
	}
	if got.owner == "" || strings.Contains(got.owner, "sub-7") {
		t.Fatalf("owner mark %q, want a mark that doesn't show the ID", got.owner)
	}
	if got.anonID != "" || b.cookies[apptest.Config().AnonCookieName()] != nil {
		t.Fatalf("the guest's anonymous ID was kept (request saw %q)", got.anonID)
	}
	if !strings.Contains(triggers(response), "ClearHTMXSession") {
		t.Fatalf("HX-Trigger %q, want ClearHTMXSession", triggers(response))
	}
	if got.user == nil || got.user.GetID() != "sub-7" || g.asked != 1 {
		t.Fatalf("handler's user %v, guard asked %d times; want sub-7, once", got.user, g.asked)
	}

	userToken, userBinding, userOwner := b.token, got.binding, got.owner
	response, _ = b.send(handler, http.MethodGet)
	if b.token != userToken || got.binding != userBinding || got.owner != userOwner {
		t.Fatal("the same user's next request changed the browser's state")
	}
	if len(response.Result().Cookies()) != 0 || triggers(response) != "" {
		t.Fatalf("the same user's next request wrote %v, HX-Trigger %q", response.Header().Values("Set-Cookie"), triggers(response))
	}

	g.user = nil
	b.send(handler, http.MethodGet)
	if b.token == userToken || got.binding == userBinding || got.owner != "" {
		t.Fatal("signing out elsewhere kept the user's token, binding or owner")
	}
}

// Requests that arrive together just after the user changed renew the state
// alike, so none leaves the browser holding a token another replaced.
func TestCSRFRenewsAlikeForRequestsThatArriveTogether(t *testing.T) {
	g := &outsideGuard{}
	handler, got := csrfApp(t, g)
	b := newBrowser(t)
	b.send(handler, http.MethodGet)

	g.user = &account{id: "sub-7"}
	first, second := *b, *b
	first.cookies, second.cookies = map[string]*http.Cookie{}, map[string]*http.Cookie{}
	for name, c := range b.cookies {
		first.cookies[name], second.cookies[name] = c, c
	}
	first.send(handler, http.MethodGet)
	firstBinding := got.binding
	second.send(handler, http.MethodGet)
	if first.token != second.token || firstBinding != got.binding {
		t.Fatalf("concurrent renewals disagree: tokens %q and %q", first.token, second.token)
	}
	name := apptest.Config().CSRFCookieName()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(first.cookies[name])
	one, _ := apptest.Config().CookieStore().Get(request, name)
	request = httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(second.cookies[name])
	other, _ := apptest.Config().CookieStore().Get(request, name)
	if one.Values[name] != other.Values[name] || one.Values[ctxkeys.FormBindingID] != other.Values[ctxkeys.FormBindingID] {
		t.Fatal("concurrent renewals wrote different cookies")
	}
}

// A page made for one user must not act for another: a state-changing
// request carrying the last user's token is refused once someone else is
// signed in, and its response carries the new token. One that now has no
// user goes on, to be sent to sign in as a guest's would be.
func TestCSRFRefusesAPageMadeForAnotherUser(t *testing.T) {
	g := &outsideGuard{user: &account{id: "ada"}}
	handler, got := csrfApp(t, g)

	for name, next := range map[string]user.IUser{"another user": &account{id: "grace"}, "a guest's page, now signed in": &account{id: "ada"}} {
		t.Run(name, func(t *testing.T) {
			if name == "a guest's page, now signed in" {
				g.user = nil
			} else {
				g.user = &account{id: "ada"}
			}
			b := newBrowser(t)
			b.send(handler, http.MethodGet)
			stale := b.token

			g.user = next
			response, _ := b.send(handler, http.MethodPost)
			if response.Code != http.StatusForbidden {
				t.Fatalf("a post with the last user's token: status %d, want 403", response.Code)
			}
			if b.token == stale || b.token == "" {
				t.Fatal("the refusal did not carry the new token")
			}
			*got = seen{}
			if response, _ := b.send(handler, http.MethodPost); response.Code != http.StatusOK || !got.reached {
				t.Fatalf("a post with the new token: status %d, reached %v", response.Code, got.reached)
			}
		})
	}

	t.Run("signed out", func(t *testing.T) {
		g.user = &account{id: "ada"}
		b := newBrowser(t)
		b.send(handler, http.MethodGet)
		g.user = nil
		*got = seen{}
		if response, _ := b.send(handler, http.MethodPost); response.Code != http.StatusOK || !got.reached || got.user != nil {
			t.Fatalf("a post after signing out elsewhere: status %d, reached %v, user %v", response.Code, got.reached, got.user)
		}
	})
}

// A token issued before Iridium recorded whose it is belongs to whoever uses
// it after the upgrade: it is kept, so no page open across the upgrade is
// refused. A guard that fails leaves the token as it is.
func TestCSRFKeepsTokensItCantJudge(t *testing.T) {
	g := &outsideGuard{user: &account{id: "ada"}}
	handler, got := csrfApp(t, g)

	name := apptest.Config().CSRFCookieName()
	seal := httptest.NewRequest(http.MethodGet, "/", nil)
	sealed := httptest.NewRecorder()
	old, _ := apptest.Config().CookieStore().New(seal, name)
	old.Values[name] = "token-from-before"
	if err := old.Save(seal, sealed); err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t)
	b.cookies[name] = sealed.Result().Cookies()[0]
	b.token = "token-from-before"

	if response, _ := b.send(handler, http.MethodPost); response.Code != http.StatusOK || b.token != "token-from-before" {
		t.Fatalf("a post with a token from before the upgrade: status %d, token %q", response.Code, b.token)
	}
	if response, _ := b.send(handler, http.MethodGet); b.token != "token-from-before" || len(response.Result().Cookies()) != 0 {
		t.Fatal("the adopted token changed for its own user")
	}

	g.user, g.err = nil, errors.New("session store unavailable")
	*got = seen{}
	response, _ := b.send(handler, http.MethodPost)
	if response.Code != http.StatusOK || b.token != "token-from-before" || triggers(response) != "" {
		t.Fatalf("with a failing guard: status %d, token %q, HX-Trigger %q", response.Code, b.token, triggers(response))
	}
	if got.owner != "" {
		t.Fatalf("a failing guard's request was given an owner mark %q", got.owner)
	}
}
