package passwordreset

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
)

type account struct {
	ID   uint
	Hash string
}

var accounts = map[uint]*account{}

func (a account) GetID() uint             { return a.ID }
func (a account) GetIdentifier() string   { return "" }
func (a account) GetPasswordHash() string { return a.Hash }
func (a account) GetByID(id uint) (user.IUser, error) {
	if found, ok := accounts[id]; ok {
		return found, nil
	}
	return nil, errors.New("not found")
}
func (a account) GetByIdentifier(string) (user.IUser, error) { return nil, errors.New("not found") }

func setup(t *testing.T) *account {
	t.Helper()
	previousConfig, previousFactory, previousNow := config.Config, user.UserFactory, now
	t.Cleanup(func() { config.Config, user.UserFactory, now = previousConfig, previousFactory, previousNow })
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	config.Config = cfg
	user.RegisterType[account]()
	accounts = map[uint]*account{4: {ID: 4, Hash: "hash-one"}}
	return accounts[4]
}

func TestATokenVerifiesForItsAccount(t *testing.T) {
	a := setup(t)
	token, err := NewToken(a, 0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(token)
	if err != nil || got.GetID() != 4 {
		t.Fatalf("Verify = %v, %v", got, err)
	}
}

// Changing the password must end every link sent before, so a link can be
// used once and a leaked old link is worthless.
func TestATokenStopsWorkingOnceThePasswordChanges(t *testing.T) {
	a := setup(t)
	token, _ := NewToken(a, time.Hour)
	a.Hash = "hash-two"
	if _, err := Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("a token made before the password changed: %v", err)
	}
}

func TestExpiredForgedAndForeignTokensAreRefused(t *testing.T) {
	a := setup(t)
	token, _ := NewToken(a, time.Minute)
	now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if _, err := Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("an expired token: %v", err)
	}
	now = time.Now

	accounts[5] = &account{ID: 5, Hash: "hash-one"}
	parts := strings.Split(token, ".")
	for name, bad := range map[string]string{
		"another account":   "5." + parts[1] + "." + parts[2],
		"a later expiry":    parts[0] + ".9999999999." + parts[2],
		"a missing account": "6." + parts[1] + "." + parts[2],
		"garbage":           "not-a-token",
		"empty":             "",
	} {
		if _, err := Verify(bad); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: Verify = %v", name, err)
		}
	}

	other := config.NewIridiumConfig()
	other.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{8}, 32))
	config.Config = other
	if _, err := Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("a token signed with another AppKey: %v", err)
	}
}
