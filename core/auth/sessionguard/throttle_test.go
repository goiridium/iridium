package sessionguard

import (
	"errors"
	"testing"

	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/password"
)

// Login had no limit on failed sign-ins: a client could guess passwords
// without end, each guess costing the server a password check. Outside
// development it now refuses an identifier from an address after 5 failures
// (the default), whether or not the account exists, so the refusal shows
// nothing about which accounts do.
func TestLoginRefusesSignInsPastTheFailureLimit(t *testing.T) {
	hash, err := password.Hash("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	useLoginUser(t, &loginTestUser{id: "3", identifier: "ada@example.com", passwordHash: hash}, "production")

	for _, account := range []struct{ name, identifier, addr string }{
		{"unknown identifier", "nobody@example.com", "203.0.113.10:4000"},
		{"known identifier", "ada@example.com", "203.0.113.11:4000"},
	} {
		t.Run(account.name, func(t *testing.T) {
			t.Parallel()
			for attempt := 1; attempt <= 5; attempt++ {
				if err := signInFrom(account.addr, account.identifier, "wrong password"); !errors.Is(err, guard.ErrInvalidCredentials) {
					t.Fatalf("failed sign-in %d: %v, want guard.ErrInvalidCredentials", attempt, err)
				}
			}
			if err := signInFrom(account.addr, account.identifier, "correct horse battery staple"); !errors.Is(err, guard.ErrTooManyAttempts) {
				t.Fatalf("the sign-in after 5 failures: %v, want guard.ErrTooManyAttempts", err)
			}
		})
	}
}
