// Package passwordreset makes and checks the tokens a password reset link
// carries. A token names an account and an expiry, signed with a key derived
// from AppKey, and is bound to the account's current password hash: once the
// password changes, every token made before stops working. Nothing is stored
// on the server.
package passwordreset

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
)

// DefaultTTL is how long a token lasts when NewToken is given no lifetime.
const DefaultTTL = time.Hour

// ErrInvalidToken means the token is malformed, forged, expired, already used
// (the password changed since), or names an account that no longer exists.
// Show the user one message for all of them.
var ErrInvalidToken = errors.New("passwordreset: the token is invalid or has expired")

// now is the clock; tests replace it.
var now = time.Now

// NewToken returns a token for u lasting ttl (DefaultTTL when ttl is zero or
// less). Put it in the link you send the user; the example reset page reads
// it from the link's last path segment. It is URL-safe.
func NewToken(u user.IUser, ttl time.Duration) (string, error) {
	if user.IsNil(u) || u.GetID() == 0 {
		return "", errors.New("passwordreset: no account to make a token for")
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	key, err := signingKey()
	if err != nil {
		return "", err
	}
	payload := strconv.FormatUint(uint64(u.GetID()), 10) + "." + strconv.FormatInt(now().Add(ttl).Unix(), 10)
	return payload + "." + base64.RawURLEncoding.EncodeToString(sign(key, payload, u.GetPasswordHash())), nil
}

// Verify returns the account token was made for, or ErrInvalidToken. It looks
// the account up through the registered user type's GetByID.
func Verify(token string) (user.IUser, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}
	id, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil || id == 0 || uint64(uint(id)) != id {
		return nil, ErrInvalidToken
	}
	expires, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || now().Unix() > expires {
		return nil, ErrInvalidToken
	}
	mac, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}
	key, err := signingKey()
	if err != nil {
		return nil, err
	}
	if user.UserFactory == nil {
		return nil, user.ErrNoUserType
	}
	factory := user.UserFactory()
	if user.IsNil(factory) {
		return nil, user.ErrNoUserType
	}
	u, err := factory.GetByID(uint(id))
	if err != nil || user.IsNil(u) || uint64(u.GetID()) != id {
		return nil, ErrInvalidToken
	}
	if !hmac.Equal(mac, sign(key, parts[0]+"."+parts[1], u.GetPasswordHash())) {
		return nil, ErrInvalidToken
	}
	return u, nil
}

// sign binds payload to the account's password hash, so a token stops working
// once the password changes.
func sign(key []byte, payload, passwordHash string) []byte {
	hash := sha256.Sum256([]byte(passwordHash))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	mac.Write([]byte{0})
	mac.Write(hash[:])
	return mac.Sum(nil)
}

// signingKey derives the token key from AppKey, so a token can't be used as
// any other value AppKey signs.
func signingKey() ([]byte, error) {
	if config.Config == nil || config.Config.AppKey == "" {
		return nil, errors.New("passwordreset: AppKey is not set")
	}
	appKey, err := base64.StdEncoding.DecodeString(config.Config.AppKey)
	if err != nil {
		return nil, errors.New("passwordreset: AppKey is not base64")
	}
	mac := hmac.New(sha256.New, appKey)
	mac.Write([]byte("iridium password reset token"))
	return mac.Sum(nil), nil
}
