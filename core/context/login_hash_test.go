package context

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

// useLoginUser makes u the only account LoginUser can find, with a config in
// the given AppEnv, for the rest of the test.
func useLoginUser(t *testing.T, u user.IUser, appEnv string) {
	t.Helper()
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() {
		config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory
	})
	user.UserFactory = func() user.IUser { return u }
	config.Config = config.NewIridiumConfig()
	config.Config.AppEnv, _ = config.ParseEnv(appEnv)
	auth.Store = sessions.NewCookieStore(
		[]byte("0123456789abcdef0123456789abcdef"),
		[]byte("0123456789abcdef0123456789abcdef"),
	)
}

// rehashingUser stores the hash LoginUser gives it.
type rehashingUser struct {
	loginTestUser
	updated []string
}

func (u *rehashingUser) GetByIdentifier(identifier string) (user.IUser, error) {
	if _, err := u.loginTestUser.GetByIdentifier(identifier); err != nil {
		return nil, err
	}
	return u, nil
}

func (u *rehashingUser) UpdatePasswordHash(hash string) error {
	u.updated = append(u.updated, hash)
	u.passwordHash = hash
	return nil
}

// Every password check cost bcrypt 14, about a second of one CPU, so each
// unauthenticated sign-in post was a lever for exhausting the server. New
// hashes are made at cost 12; a hash made at another cost still verifies,
// and a user model that can store a hash gets one at the new cost when it
// signs in.
func TestNewPasswordHashesUseCost12(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if cost, err := bcrypt.Cost([]byte(hash)); err != nil || cost != 12 {
		t.Fatalf("HashPassword made a cost %d hash (%v), want 12", cost, err)
	}

	// A hash made at another cost, as older Iridium versions made them at 14.
	legacy, err := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	u := &rehashingUser{loginTestUser: loginTestUser{id: 7, identifier: "ada@example.com", passwordHash: string(legacy)}}
	useLoginUser(t, u, "development")

	signIn := func() {
		t.Helper()
		ctx := NewContext(httptest.NewRequest("POST", "http://localhost/admin/login", nil), httptest.NewRecorder())
		if _, err := ctx.LoginUser("ada@example.com", "correct horse battery staple"); err != nil {
			t.Fatalf("sign-in with a hash of another cost: %v", err)
		}
	}
	signIn()
	if len(u.updated) != 1 {
		t.Fatalf("the user was given %d new hashes, want 1", len(u.updated))
	}
	if cost, _ := bcrypt.Cost([]byte(u.updated[0])); cost != 12 {
		t.Fatalf("the new hash has cost %d, want 12", cost)
	}
	signIn()
	if len(u.updated) != 1 {
		t.Fatalf("a hash already at cost 12 was replaced again")
	}
}
