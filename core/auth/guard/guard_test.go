package guard

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
)

type account struct{ id string }

func (a *account) GetID() string { return a.id }

// countingGuard answers with user and err, counting the times it is asked.
type countingGuard struct {
	user  user.IUser
	err   error
	panic any
	asked int
}

func (g *countingGuard) User(*http.Request) (user.IUser, error) {
	g.asked++
	if g.panic != nil {
		panic(g.panic)
	}
	return g.user, g.err
}

func (g *countingGuard) LoginURL(*http.Request, string, string) string { return "/login" }

func (g *countingGuard) Logout(http.ResponseWriter, *http.Request, string) (string, error) {
	return "/", nil
}

// A request with a memo asks the guard once, however often its user is
// looked up; one without asks each time.
func TestResolveAsksTheGuardOncePerRequest(t *testing.T) {
	g := &countingGuard{user: &account{id: "7"}}
	r := httptest.NewRequest(http.MethodGet, "/admin", nil)
	r = WithMemo(g, WithMemo(g, r))
	for range 3 {
		if u, err := Resolve(g, r); err != nil || u.GetID() != "7" {
			t.Fatalf("Resolve = (%v, %v), want user 7", u, err)
		}
	}
	if g.asked != 1 {
		t.Fatalf("the guard was asked %d times for one request, want 1", g.asked)
	}

	bare := httptest.NewRequest(http.MethodGet, "/admin", nil)
	Resolve(g, bare)
	Resolve(g, bare)
	if g.asked != 3 {
		t.Fatalf("without a memo the guard was asked %d times in all, want 3", g.asked)
	}
}

// Code that has only the request's context finds the user too: the auth
// middleware's, or else the guard's, through the request's memo, which asks
// the guard once whichever way it is asked. A context without either is a
// guest's, and Forget's fresh memo asks the same guard again.
func TestFromContextFindsTheRequestsUser(t *testing.T) {
	g := &countingGuard{user: &account{id: "7"}}
	r := WithMemo(g, httptest.NewRequest(http.MethodGet, "/admin", nil))
	for range 2 {
		if u, err := FromContext(r.Context()); err != nil || u == nil || u.GetID() != "7" {
			t.Fatalf("FromContext = (%v, %v), want user 7", u, err)
		}
	}
	if u, err := Resolve(g, r); err != nil || u.GetID() != "7" || g.asked != 1 {
		t.Fatalf("Resolve = (%v, %v) with the guard asked %d times, want user 7, asked once", u, err, g.asked)
	}
	if u, _ := FromContext(Forget(r.Context())); u == nil || u.GetID() != "7" || g.asked != 2 {
		t.Fatalf("after Forget FromContext = %v with the guard asked %d times, want user 7, asked again", u, g.asked)
	}

	signedIn := context.WithValue(r.Context(), ctxkeys.User, user.IUser(&account{id: "mw"}))
	if u, _ := FromContext(signedIn); u == nil || u.GetID() != "mw" {
		t.Fatalf("FromContext = %v, want the auth middleware's user", u)
	}
	for name, ctx := range map[string]context.Context{
		"no memo":  context.Background(),
		"no guard": WithMemo(nil, httptest.NewRequest(http.MethodGet, "/admin", nil)).Context(),
	} {
		if u, err := FromContext(ctx); u != nil || err != nil {
			t.Fatalf("%s: FromContext = (%v, %v), want a guest", name, u, err)
		}
	}
	if g.asked != 2 {
		t.Fatalf("the guard was asked %d times in all, want 2", g.asked)
	}
}

// What a guard answers is checked before anything trusts it: no guard and a
// typed nil are a guest, a user without an ID an error, and a panic an error
// rather than a crashed request.
func TestResolveChecksTheGuardsAnswer(t *testing.T) {
	failure := errors.New("session store unavailable")
	var none *account
	cases := []struct {
		name     string
		guard    Guard
		wantUser bool
		wantErr  func(error) bool
	}{
		{"no guard", nil, false, func(err error) bool { return err == nil }},
		{"guest", &countingGuard{}, false, func(err error) bool { return err == nil }},
		{"typed nil", &countingGuard{user: none}, false, func(err error) bool { return err == nil }},
		{"no ID", &countingGuard{user: &account{}}, false, func(err error) bool { return errors.Is(err, ErrNoID) }},
		{"error", &countingGuard{err: failure}, false, func(err error) bool { return errors.Is(err, failure) }},
		{"panic", &countingGuard{panic: "boom"}, false, func(err error) bool { return err != nil && strings.Contains(err.Error(), "boom") }},
		{"user", &countingGuard{user: &account{id: "u-1"}}, true, func(err error) bool { return err == nil }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u, err := Resolve(c.guard, httptest.NewRequest(http.MethodGet, "/admin", nil))
			if (u != nil) != c.wantUser || !c.wantErr(err) {
				t.Fatalf("Resolve = (%v, %v)", u, err)
			}
			if ID(u) == "" && c.wantUser {
				t.Fatalf("ID of the resolved user is empty")
			}
		})
	}
}
