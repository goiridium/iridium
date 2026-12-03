package ctxbase

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/throttle"
	"golang.org/x/crypto/bcrypt"
)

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
// checks are running. It gives up with ErrTooManyAttempts after
// maxPasswordCheckWait, or with the request's error when the client has gone.
// In development checks are not capped, as sign-ins aren't limited there.
func (c *Context) withPasswordCheck(check func()) error {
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
	if c.Request != nil {
		gone = c.Request.Context().Done()
	}
	timer := time.NewTimer(maxPasswordCheckWait)
	defer timer.Stop()
	select {
	case slots <- struct{}{}:
	case <-gone:
		return c.Request.Context().Err()
	case <-timer.C:
		return ErrTooManyAttempts
	}
	defer func() { <-slots }()
	check()
	return nil
}
