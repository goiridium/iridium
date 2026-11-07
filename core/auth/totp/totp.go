// Package totp makes and checks time-based one-time passwords (RFC 6238), the
// six-digit codes authenticator apps show. Secrets are base32, as those apps
// expect.
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// Digits is how many digits a code has.
	Digits = 6
	// Period is how long one code lasts.
	Period = 30 * time.Second
	// Skew is how many periods before and after the current one a code is
	// still accepted from, for clocks that drift and users who type slowly.
	Skew = 1
	// secretBytes is the length of a new secret: 160 bits, as RFC 4226
	// recommends for HMAC-SHA1.
	secretBytes = 20
)

// ErrInvalidSecret is returned for a secret that isn't base32.
var ErrInvalidSecret = errors.New("totp: the secret is not base32")

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateSecret returns a new random secret, base32 without padding. Store it
// with the account (encrypted, if you can) once the user has confirmed a code
// from it.
func GenerateSecret() (string, error) {
	b := make([]byte, secretBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return encoding.EncodeToString(b), nil
}

// URI is the otpauth:// address an authenticator app reads, usually from a
// QR code, to add the account: issuer is your app's name and account the
// user's identifier.
func URI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", fmt.Sprint(Digits))
	q.Set("period", fmt.Sprint(int(Period/time.Second)))
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// Code is the code for secret at t.
func Code(secret string, t time.Time) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}
	return code(key, counter(t)), nil
}

// Validate reports whether code is the code for secret at t, or within Skew
// periods of it. Spaces and dashes in code are ignored. A code stays valid for
// its whole window, so to refuse a code used once already, use Match and a
// ReplayGuard (or store the last accepted counter per account).
func Validate(code, secret string, t time.Time) bool {
	_, ok := Match(code, secret, t)
	return ok
}

// Match is Validate that also returns the counter (the 30-second window
// number) of the code that matched. Accept a counter for an account only once,
// and only above the last one it used.
func Match(code, secret string, t time.Time) (uint64, bool) {
	key, err := decodeSecret(secret)
	if err != nil {
		return 0, false
	}
	code = strings.NewReplacer(" ", "", "-", "").Replace(code)
	if len(code) != Digits {
		return 0, false
	}
	now := counter(t)
	var matched uint64
	found := 0
	for offset := -Skew; offset <= Skew; offset++ {
		// Check every window, so the time taken doesn't show which matched.
		hit := subtle.ConstantTimeCompare([]byte(codeAt(key, now, offset)), []byte(code))
		if hit == 1 && found == 0 {
			matched = uint64(int64(now) + int64(offset))
		}
		found |= hit
	}
	return matched, found == 1
}

// ReplayGuard remembers, in memory, the last counter each account used, so a
// code can't be used twice: not by an attacker who saw it, nor by the user
// submitting twice. Entries expire once their codes can't be valid anymore.
// It is per process: behind a load balancer each instance remembers on its
// own, so store the last counter with the account when that matters.
type ReplayGuard struct {
	mu   sync.Mutex
	last map[string]uint64
	seen map[string]time.Time
}

// NewReplayGuard returns an empty ReplayGuard.
func NewReplayGuard() *ReplayGuard {
	return &ReplayGuard{last: map[string]uint64{}, seen: map[string]time.Time{}}
}

// Use records that account used the code of counter, and reports false when
// the account already used it or a later one.
func (g *ReplayGuard) Use(account string, counter uint64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	ttl := time.Duration(2*Skew+1) * Period
	for name, at := range g.seen {
		if now.Sub(at) > ttl {
			delete(g.seen, name)
			delete(g.last, name)
		}
	}
	if last, ok := g.last[account]; ok && counter <= last {
		return false
	}
	g.last[account] = counter
	g.seen[account] = now
	return true
}

func codeAt(key []byte, now uint64, offset int) string {
	if offset < 0 && uint64(-offset) > now {
		return ""
	}
	return code(key, uint64(int64(now)+int64(offset)))
}

func counter(t time.Time) uint64 {
	return uint64(t.Unix()) / uint64(Period/time.Second)
}

// code is the HOTP value (RFC 4226) of key at counter c.
func code(key []byte, c uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], c)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", Digits, value%1_000_000)
}

func decodeSecret(secret string) ([]byte, error) {
	secret = strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(secret))
	secret = strings.TrimRight(secret, "=")
	key, err := encoding.DecodeString(secret)
	if err != nil || len(key) == 0 {
		return nil, ErrInvalidSecret
	}
	return key, nil
}
