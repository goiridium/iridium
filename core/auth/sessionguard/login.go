package sessionguard

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/password"
	"github.com/goiridium/iridium/core/auth/throttle"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Login signs in the user identifier names when password is theirs, and
// starts their session. A sign-in takes at least half a second, so its
// timing doesn't show whether the account exists.
//
// Outside development, failed sign-ins are limited per identifier and client
// address (config LoginThrottle): past a limit Login answers
// guard.ErrTooManyAttempts, whether or not the account exists. It answers
// guard.ErrInvalidCredentials for an unknown identifier and a wrong password
// alike, and for a user without a password (user.WithPassword).
func (g *Guard) Login(w http.ResponseWriter, r *http.Request, identifier, secret string) (user.IUser, error) {
	start := time.Now()
	box := loginTimebox()
	defer func() {
		if elapsed := time.Since(start); elapsed < box {
			time.Sleep(box - elapsed)
		}
	}()

	allowed, done := beginLogin(r, identifier)
	if !allowed {
		return nil, guard.ErrTooManyAttempts
	}
	u, err := g.checkCredentials(r, identifier, secret)
	switch {
	case err == nil:
		done(throttle.Succeeded)
	case errors.Is(err, guard.ErrInvalidCredentials):
		done(throttle.Failed)
	default:
		done(throttle.Neither)
	}
	if err != nil {
		return nil, err
	}
	if err := startSession(w, r, u, time.Now()); err != nil {
		return nil, err
	}
	return u, nil
}

// dummyHash is what a sign-in with no account to check compares against, so
// it costs as much as one with an account. It is built on first use.
var dummyHash = sync.OnceValue(func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("iridium-dummy-"+uuid.New().String()), password.Cost)
	if err != nil {
		panic("failed to initialize auth dummy hash: " + err.Error())
	}
	return h
})

var loginTimebox = func() time.Duration {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 600 * time.Millisecond
	}
	jitter := time.Duration(binary.LittleEndian.Uint64(b[:]) % uint64(100*time.Millisecond))
	return 500*time.Millisecond + jitter
}

// checkCredentials returns the account identifier names when secret is its
// password, and guard.ErrInvalidCredentials otherwise. Every path compares
// one hash, taking its turn among the concurrent checks, so an unknown
// identifier costs and waits as long as a known one.
func (g *Guard) checkCredentials(r *http.Request, identifier, secret string) (user.IUser, error) {
	// A longer password would make bcrypt work harder for nothing: it reads
	// only the first 72 bytes.
	if len(secret) > password.MaxLength {
		return nil, g.refuse(r)
	}
	u, err := g.users.FindByIdentifier(r.Context(), identifier)
	if err != nil {
		// Answered as an unknown identifier is, so that it shows no one
		// which accounts exist, and reported.
		if r.Context().Err() == nil {
			report.Errorf(r, "sessionguard: looking up the account signing in failed (FindByIdentifier returns nil and no error for an unknown identifier): %w", err)
		}
		return nil, g.refuse(r)
	}
	withPassword, ok := u.(user.WithPassword)
	if user.IsNil(u) || !ok {
		return nil, g.refuse(r)
	}
	hash := withPassword.GetPasswordHash()
	matches, err := passwordMatches(r, []byte(hash), secret)
	if err != nil {
		return nil, err
	}
	if !matches {
		return nil, guard.ErrInvalidCredentials
	}
	if u.GetID() == "" {
		return nil, guard.ErrNoID
	}
	_ = withPasswordCheck(r, func() { g.rehash(r.Context(), u, hash, secret) })
	return u, nil
}

// refuse checks the dummy hash, as a sign-in for an account would, and
// answers guard.ErrInvalidCredentials.
func (g *Guard) refuse(r *http.Request) error {
	if _, err := passwordMatches(r, dummyHash(), "wrong"); err != nil {
		return err
	}
	return guard.ErrInvalidCredentials
}

// rehash stores a new hash of the password that just signed in when the
// stored one was made at another cost and the provider can store one
// (user.PasswordHashUpdater).
func (g *Guard) rehash(ctx context.Context, u user.IUser, hash, secret string) {
	updater, ok := g.users.(user.PasswordHashUpdater)
	if !ok || !password.Outdated(hash) {
		return
	}
	fresh, err := password.Hash(secret)
	if err == nil {
		err = updater.UpdatePasswordHash(ctx, u, fresh)
	}
	if err != nil {
		logger.Error("Unable to store the new hash of a password: %v", err)
	}
}

// passwordMatches compares secret with hash once a password check may run.
func passwordMatches(r *http.Request, hash []byte, secret string) (bool, error) {
	var matches bool
	err := withPasswordCheck(r, func() {
		matches = compareHashAndPassword(hash, []byte(secret)) == nil
	})
	return matches, err
}

// compareHashAndPassword is the password check; tests replace it to watch
// how many run at once.
var compareHashAndPassword = bcrypt.CompareHashAndPassword

// maxPasswordCheckWait is how long a sign-in waits for its turn to check a
// password before it is refused.
const maxPasswordCheckWait = 10 * time.Second

// loginLimits holds the failure counts and the password-check slots of the
// config they were made for.
var loginLimits struct {
	mu      sync.Mutex
	config  *config.IridiumConfig
	limiter *throttle.Limiter
	slots   chan struct{}
}

// loginState returns the failure counts and the password-check slots (nil
// when checks are not capped) for the current config. Another config (an app
// set up again, as tests do) starts both over.
func loginState() (*throttle.Limiter, chan struct{}) {
	loginLimits.mu.Lock()
	defer loginLimits.mu.Unlock()
	cfg := config.Config
	if loginLimits.limiter == nil || loginLimits.config != cfg {
		loginLimits.config = cfg
		loginLimits.limiter = throttle.New()
		loginLimits.slots = nil
	}
	size := cfg.GetLoginThrottle().MaxConcurrentChecks
	switch {
	case size <= 0:
		loginLimits.slots = nil
	case cap(loginLimits.slots) != size:
		// Checks holding a slot of the old channel give it back there.
		loginLimits.slots = make(chan struct{}, size)
	}
	return loginLimits.limiter, loginLimits.slots
}

// beginLogin reserves a sign-in for identifier from the request's client
// against the failure limits, and reports whether it may go ahead. The limits
// are off in development and when LoginThrottle.Disabled is set.
func beginLogin(r *http.Request, identifier string) (bool, func(throttle.Outcome)) {
	cfg := config.Config
	limits := cfg.GetLoginThrottle()
	if cfg.IsDevelopment() || limits.Disabled {
		return true, func(throttle.Outcome) {}
	}
	limiter, _ := loginState()
	var trustedProxies []netip.Prefix
	if cfg != nil {
		trustedProxies = cfg.TrustedProxies
	}
	address := ""
	if r != nil {
		address = throttle.ClientAddress(r, trustedProxies)
	}
	account := identifierKey(identifier)
	return limiter.Begin(
		throttle.Limits{Window: limits.Window, BlockDuration: limits.BlockDuration, MaxEntries: limits.MaxEntries},
		throttle.Key{Name: "pair:" + account + "@" + address, Max: limits.MaxFailures, ClearOnSuccess: true},
		throttle.Key{Name: "identifier:" + account, Max: limits.MaxFailuresPerIdentifier},
		throttle.Key{Name: "address:" + address, Max: limits.MaxFailuresPerAddress},
	)
}

// identifierKey is how the failure limits name an identifier: trimmed and
// lower-cased, since most apps look accounts up regardless of case, and
// hashed, since its length is the client's choice.
func identifierKey(identifier string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(identifier))))
	return hex.EncodeToString(sum[:])
}

// withPasswordCheck runs check once fewer than MaxConcurrentChecks password
// checks are running. It gives up with guard.ErrTooManyAttempts after
// maxPasswordCheckWait, or with the request's error when the client has gone.
// In development checks are not capped, as sign-ins aren't limited there.
func withPasswordCheck(r *http.Request, check func()) error {
	if config.Config.IsDevelopment() {
		check()
		return nil
	}
	_, slots := loginState()
	if slots == nil {
		check()
		return nil
	}
	var gone <-chan struct{}
	if r != nil {
		gone = r.Context().Done()
	}
	timer := time.NewTimer(maxPasswordCheckWait)
	defer timer.Stop()
	select {
	case slots <- struct{}{}:
	case <-gone:
		return r.Context().Err()
	case <-timer.C:
		return guard.ErrTooManyAttempts
	}
	defer func() { <-slots }()
	check()
	return nil
}
