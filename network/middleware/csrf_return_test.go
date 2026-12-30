package middleware

import (
	"maps"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/sse"
	"golang.org/x/crypto/bcrypt"
)

// passwordAccount signs in with its ID and signInPassword.
type passwordAccount struct{ id, hash string }

func (a *passwordAccount) GetID() string           { return a.id }
func (a *passwordAccount) GetIdentifier() string   { return a.id }
func (a *passwordAccount) GetPasswordHash() string { return a.hash }

const signInPassword = "correct horse"

// signInApp is CSRF in front of Iridium's own sign-in, for ada and grace: a
// page, and routes that sign in and out.
type signInApp struct {
	http.Handler
	// got is what the page last saw.
	got seen

	mu          sync.Mutex
	reconnected []string
}

// newSignInApp returns the app and a browser with its page open, signed in to
// by nobody.
func newSignInApp(t *testing.T) (*signInApp, *browser) {
	t.Helper()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	hash, err := bcrypt.GenerateFromPassword([]byte(signInPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	testauth.Use(t, &passwordAccount{"ada", string(hash)}, &passwordAccount{"grace", string(hash)})

	app := &signInApp{}
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/orders", func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		app.got = seen{reached: true, binding: ctx.GetFormBindingID(), anonID: ctx.AnonSession()}
		app.got.sessionEnded, _ = r.Context().Value(ctxkeys.SessionEnded).(bool)
	})
	mux.HandleFunc("/admin/login/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		if _, err := ctx.LoginUser(r.PathValue("id"), signInPassword); err != nil {
			t.Errorf("signing in: %v", err)
		}
	})
	mux.HandleFunc("/admin/logout", func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		if err := ctx.LogoutUser(); err != nil {
			t.Errorf("signing out: %v", err)
		}
	})

	broker := sse.NewBroker()
	broker.Relay(func(e sse.Envelope) {
		if e.Key == sse.ReconnectEvent && e.SessionID != nil {
			app.mu.Lock()
			defer app.mu.Unlock()
			app.reconnected = append(app.reconnected, *e.SessionID)
		}
	})
	csrf := CSRF(mux)
	app.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		csrf.ServeHTTP(w, withPanelPath(r.WithContext(sse.NewContext(r.Context(), broker)), "/admin"))
	})
	b := newBrowser(t)
	b.open(app)
	return app, b
}

// ended returns the anonymous IDs whose streams were asked to reconnect.
func (app *signInApp) ended() []string {
	app.mu.Lock()
	defer app.mu.Unlock()
	return slices.Clone(app.reconnected)
}

// openPage is what a tab holds: the token it sends, and what its form's draft
// is bound to.
type openPage struct{ token, binding, anonID string }

// open loads the app's page in the browser.
func (b *browser) open(app *signInApp) openPage {
	b.t.Helper()
	b.send(app, http.MethodGet)
	return openPage{token: b.token, binding: app.got.binding, anonID: app.got.anonID}
}

// save posts the page's form, as the tab that holds page does, and returns
// the status.
func (b *browser) save(app *signInApp, page openPage) int {
	b.t.Helper()
	b.token = page.token
	response, _ := b.send(app, http.MethodPost)
	return response.Code
}

// signIn signs in, and fails the test unless that gives the browser a new
// session.
func (b *browser) signIn(app *signInApp, id string) {
	b.t.Helper()
	response, _ := b.visit(app, http.MethodPost, "/admin/login/"+id)
	if findCookie(response.Result().Cookies(), apptest.Config().SessionCookieName()) == nil {
		b.t.Fatalf("signing in as %s: status %d, and no new session", id, response.Code)
	}
}

func (b *browser) signOut(app *signInApp) { b.visit(app, http.MethodPost, "/admin/logout") }

// endSession is the session's end: the browser drops the cookie at its age.
func (b *browser) endSession(*signInApp) {
	delete(b.cookies, apptest.Config().SessionCookieName())
}

// Someone signs in again in one tab, after their session ended or they signed
// out. The form they left open in another tab was refused as out of date, and
// then had lost its draft, with what was typed in it. The token, the form
// binding and the anonymous ID are theirs again, for the first request that
// comes, and never a guest's in between.
func TestSigningInAgainKeepsTheUsersOpenPages(t *testing.T) {
	for name, leave := range map[string]func(*browser, *signInApp){
		"after the session ended": (*browser).endSession,
		"after signing out":       (*browser).signOut,
	} {
		t.Run(name, func(t *testing.T) {
			app, b := newSignInApp(t)
			b.signIn(app, "ada")
			left := b.open(app)

			leave(b, app)
			guest := b.open(app)
			if guest.token == left.token || guest.binding == left.binding || guest.anonID == left.anonID {
				t.Fatalf("a guest got what belongs to the last user: %+v, then %+v", left, guest)
			}

			b.signIn(app, "ada")
			if code := b.save(app, left); code != http.StatusOK {
				t.Errorf("saving the page left open: status %d, want 200", code)
			}
			if app.got.binding != left.binding || app.got.anonID != left.anonID {
				t.Errorf("the page left open was given %+v, want what %+v holds", app.got, left)
			}
			if code := b.save(app, guest); code != http.StatusForbidden {
				t.Errorf("a guest's page acting for the user signed in now: status %d, want 403", code)
			}

			leave(b, app)
			if next := b.open(app); next.token == guest.token || next.binding == guest.binding || next.anonID == guest.anonID {
				t.Errorf("the next guest got the last one's: %+v, then %+v", guest, next)
			}
		})
	}
}

// Someone who has signed out in one window saves the form another still shows.
// They are asked to sign in, as when the save is what finds the session gone;
// it was refused as out of date. What the page asks for by itself is refused,
// so that it stays where it is, with what was typed.
func TestAPageLeftOpenIsSentToSignInByItsUser(t *testing.T) {
	app, b := newSignInApp(t)
	b.signIn(app, "ada")
	left := b.open(app)
	b.signOut(app)
	guest := b.open(app)

	b.background = true
	if code := b.save(app, left); code != http.StatusForbidden {
		t.Errorf("a refresh of the page left open: status %d, want 403", code)
	}
	b.background = false
	app.got = seen{}
	if code := b.save(app, left); code != http.StatusOK || !app.got.reached || app.got.user != nil || app.got.binding != guest.binding {
		t.Errorf("a save from the page left open: status %d, handled as %+v, want a guest's", code, app.got)
	}
	if code := b.save(app, openPage{token: "made-up"}); code != http.StatusForbidden {
		t.Errorf("a token of no page's: status %d, want 403", code)
	}

	b.signIn(app, "grace")
	if code := b.save(app, left); code != http.StatusForbidden {
		t.Errorf("a save from ada's page once grace has signed in: status %d, want 403", code)
	}
}

// Signing in while signed in, as the same user, renews the session and leaves
// the browser's open pages and their streams alone.
func TestSigningInTwiceKeepsTheUsersOpenPages(t *testing.T) {
	app, b := newSignInApp(t)
	b.signIn(app, "ada")
	left := b.open(app)
	time.Sleep(streamsEndAfter + 100*time.Millisecond)
	before := app.ended()

	b.signIn(app, "ada")
	if code := b.save(app, left); code != http.StatusOK || app.got.binding != left.binding || app.got.anonID != left.anonID {
		t.Errorf("saving the page left open: status %d, given %+v, want what %+v holds", code, app.got, left)
	}
	time.Sleep(streamsEndAfter + 100*time.Millisecond)
	if ended := app.ended(); len(ended) != len(before) {
		t.Errorf("the user's own streams were ended: %q", ended[len(before):])
	}
}

// Another account starts the browser over, whether the last one signed out,
// lost its session or was still signed in: nothing of the last user's works
// for it, nor for the last user once another has signed in.
func TestAnotherUserSigningInStartsTheBrowserOver(t *testing.T) {
	for name, leave := range map[string]func(*browser, *signInApp){
		"after the session ended": func(b *browser, app *signInApp) { b.endSession(app); b.open(app) },
		"after signing out":       func(b *browser, app *signInApp) { b.signOut(app); b.open(app) },
		"while still signed in":   func(*browser, *signInApp) {},
	} {
		t.Run(name, func(t *testing.T) {
			app, b := newSignInApp(t)
			b.signIn(app, "ada")
			ada := b.open(app)

			leave(b, app)
			b.signIn(app, "grace")
			if code := b.save(app, ada); code != http.StatusForbidden {
				t.Errorf("ada's page acting for grace: status %d, want 403", code)
			}
			grace := b.open(app)
			if grace.token == ada.token || grace.binding == ada.binding || grace.anonID == ada.anonID {
				t.Errorf("grace got what belongs to ada: %+v, then %+v", ada, grace)
			}

			b.signOut(app)
			b.open(app)
			b.signIn(app, "ada")
			if code := b.save(app, ada); code != http.StatusForbidden {
				t.Errorf("ada's page from before grace signed in: status %d, want 403", code)
			}
		})
	}
}

// A guest is told that their session ended only when it did: not in a browser
// nobody signed in with, nor in one whose user signed out.
func TestAnEndedSessionIsToldFromASignOut(t *testing.T) {
	app, b := newSignInApp(t)
	expect := func(when string, want bool) {
		t.Helper()
		for _, request := range []string{"first", "next"} {
			if b.open(app); app.got.sessionEnded != want {
				t.Errorf("%s, the %s request is told the session ended: %t, want %t", when, request, app.got.sessionEnded, want)
			}
		}
	}

	expect("a new visitor", false)
	b.signIn(app, "ada")
	expect("signed in", false)
	b.endSession(app)
	expect("after the session's end", true)
	b.signIn(app, "ada")
	expect("signed in again", false)
	session := b.cookies[apptest.Config().SessionCookieName()]
	b.signOut(app)
	expect("after signing out", false)

	// A sign-out that takes a page of its own, such as an identity
	// provider's, which the user turned back from.
	b.signIn(app, "ada")
	b.signOut(app)
	b.cookies[session.Name] = session
	expect("still signed in", false)
	b.endSession(app)
	expect("after that session's end", true)
}

// The streams of a user's other tabs went on receiving the user's messages
// after they had signed out. A change of the browser's user ends the streams
// opened for the last one, by the anonymous ID they were opened with, once
// the browser has the new user's cookies.
func TestAChangeOfUserEndsTheLastUsersStreams(t *testing.T) {
	app, b := newSignInApp(t)
	guest := b.open(app)
	b.signIn(app, "ada")
	ada := b.open(app)
	b.signOut(app)
	b.open(app)
	if early := app.ended(); len(early) != 0 {
		t.Errorf("streams ended before the browser had its new cookies: %q", early)
	}
	time.Sleep(streamsEndAfter + 100*time.Millisecond)
	ended := app.ended()
	if len(ended) != 2 || !slices.Contains(ended, guest.anonID) || !slices.Contains(ended, ada.anonID) {
		t.Errorf("the streams of %q ended, want the guest's (%s) and ada's (%s)", ended, guest.anonID, ada.anonID)
	}
}

// Requests that arrive together once a user is back get the same values, so
// none leaves the browser holding a token another replaced.
func TestAReturningUsersRequestsAgree(t *testing.T) {
	app, b := newSignInApp(t)
	b.signIn(app, "ada")
	left := b.open(app)
	b.endSession(app)
	b.open(app)
	b.signIn(app, "ada")

	for range 2 {
		request := newBrowser(t)
		maps.Copy(request.cookies, b.cookies)
		if page := request.open(app); page != left {
			t.Errorf("one of the requests got %+v, want %+v", page, left)
		}
	}
}
