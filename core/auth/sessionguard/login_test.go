package sessionguard

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/password"
	"github.com/goiridium/iridium/core/auth/user"
	"golang.org/x/crypto/bcrypt"
)

// rehashingUsers is a provider that stores the hashes Login gives it.
type rehashingUsers struct {
	lookup
	updated []string
}

func (p *rehashingUsers) UpdatePasswordHash(_ context.Context, u user.IUser, hash string) error {
	p.updated = append(p.updated, hash)
	u.(*loginTestUser).passwordHash = hash
	return nil
}

// Every password check cost bcrypt 14, about a second of one CPU, so each
// unauthenticated sign-in post was a lever for exhausting the server. New
// hashes are made at cost 12; a hash made at another cost still verifies,
// and a provider that can store a hash gets one at the new cost when its
// user signs in.
func TestNewPasswordHashesUseCost12(t *testing.T) {
	hash, err := password.Hash("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if cost, err := bcrypt.Cost([]byte(hash)); err != nil || cost != 12 {
		t.Fatalf("password.Hash made a cost %d hash (%v), want 12", cost, err)
	}

	// A hash made at another cost, as older Iridium versions made them at 14.
	legacy, err := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	account := &loginTestUser{id: "7", identifier: "ada@example.com", passwordHash: string(legacy)}
	users := &rehashingUsers{lookup: accounts(account)}
	g := useApp(t, users, "development")

	signIn := func() {
		t.Helper()
		request := httptest.NewRequest("POST", "http://localhost/admin/login", nil)
		if _, err := g.Login(httptest.NewRecorder(), request, "ada@example.com", "correct horse battery staple"); err != nil {
			t.Fatalf("sign-in with a hash of another cost: %v", err)
		}
	}
	signIn()
	if len(users.updated) != 1 {
		t.Fatalf("the provider was given %d new hashes, want 1", len(users.updated))
	}
	if cost, _ := bcrypt.Cost([]byte(users.updated[0])); cost != 12 {
		t.Fatalf("the new hash has cost %d, want 12", cost)
	}
	signIn()
	if len(users.updated) != 1 {
		t.Fatalf("a hash already at cost 12 was replaced again")
	}
}

// noPassword is a user who signs in elsewhere: it has no password hash.
type noPassword struct{ id string }

func (u noPassword) GetID() string { return u.id }

// A sign-in is refused, never a panic, whatever the lookup answers: nothing
// (a nil *User and no error, as a Find that matched nothing), a user without
// a password, a matching user who isn't saved, or an error, which is
// refused as an unknown identifier is so that it shows nothing.
func TestLoginRefusesWhatTheLookupCantVouchFor(t *testing.T) {
	hash, err := password.Hash("secret")
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("database unavailable")
	cases := []struct {
		name string
		find func(string) (user.IUser, error)
		want error
	}{
		{"typed nil", func(string) (user.IUser, error) { var none *loginTestUser; return none, nil }, guard.ErrInvalidCredentials},
		{"no password", func(string) (user.IUser, error) { return noPassword{id: "3"}, nil }, guard.ErrInvalidCredentials},
		{"unsaved user", func(string) (user.IUser, error) { return &loginTestUser{passwordHash: hash}, nil }, guard.ErrNoID},
		{"lookup error", func(string) (user.IUser, error) { return nil, failure }, guard.ErrInvalidCredentials},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := useApp(t, lookup{byIdentifier: c.find}, "development")
			signIn := func() (err error) {
				defer func() {
					if recovered := recover(); recovered != nil {
						err = fmt.Errorf("panicked: %v", recovered)
					}
				}()
				recorder := httptest.NewRecorder()
				_, err = g.Login(recorder, httptest.NewRequest("POST", "http://localhost/admin/login", nil), "ada@example.com", "secret")
				if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
					t.Errorf("a refused sign-in set %v", recorder.Header().Values("Set-Cookie"))
				}
				return err
			}
			if err := signIn(); !errors.Is(err, c.want) {
				t.Fatalf("Login: %v, want %v", err, c.want)
			}
		})
	}
}
