package example

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/iridiumgo/iridium/i18n"
)

// IPRateLimiterConfig configures an IPRateLimiter.
type IPRateLimiterConfig struct {
	// MaxAttempts is how many failed sign-ins a client address may make
	// before it is blocked.
	MaxAttempts   int
	Window        time.Duration
	BlockDuration time.Duration
	MaxEntries    int
	OnBlocked     func(w http.ResponseWriter, r *http.Request)
}

var DefaultConfig = IPRateLimiterConfig{
	MaxAttempts:   10,
	Window:        10 * time.Minute,
	BlockDuration: 15 * time.Minute,
	MaxEntries:    5000,
	OnBlocked: func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, i18n.T(r.Context(), "errors.too_many_attempts"), http.StatusTooManyRequests)
	},
}

type ipEntry struct {
	attempts  int
	blockedAt time.Time
	lastSeen  time.Time
}

type IPRateLimiter struct {
	mu       sync.Mutex
	entries  map[string]*ipEntry
	config   IPRateLimiterConfig
	stop     chan struct{}
	stopOnce sync.Once
}

func NewDefaultIPRateLimiter() *IPRateLimiter {
	return NewIPRateLimiter(DefaultConfig)
}

// NewIPRateLimiter constructs a rate limiter and starts its background
// cleanup goroutine. Call Stop() to halt the goroutine when the limiter is
// no longer needed (shutdown, hot reload, test teardown); otherwise it
// runs until process exit.
func NewIPRateLimiter(cfg IPRateLimiterConfig) *IPRateLimiter {
	rl := &IPRateLimiter{
		entries: make(map[string]*ipEntry),
		config:  cfg,
		stop:    make(chan struct{}),
	}
	go rl.cleanupLoop()
	return rl
}

// Stop halts the background cleanup goroutine. Safe to call multiple times.
func (rl *IPRateLimiter) Stop() {
	rl.stopOnce.Do(func() { close(rl.stop) })
}

func (rl *IPRateLimiter) cleanupLoop() {
	ticker := time.NewTicker(rl.config.Window)
	defer ticker.Stop()
	for {
		select {
		case <-rl.stop:
			return
		case <-ticker.C:
			rl.mu.Lock()
			now := time.Now()
			for ip, entry := range rl.entries {
				// If not blocked and hasn't been seen in a full window, delete it
				if entry.blockedAt.IsZero() && now.Sub(entry.lastSeen) > rl.config.Window {
					delete(rl.entries, ip)
				}
			}
			rl.mu.Unlock()
		}
	}
}

// blocked reports whether ip is blocked, clearing a block that has run out.
func (rl *IPRateLimiter) blocked(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	entry, exists := rl.entries[ip]
	if !exists || entry.blockedAt.IsZero() {
		return false
	}
	if time.Since(entry.blockedAt) < rl.config.BlockDuration {
		return true
	}
	entry.blockedAt = time.Time{}
	entry.attempts = 0
	return false
}

// recordFailure counts a failed sign-in from ip, blocking it at MaxAttempts.
func (rl *IPRateLimiter) recordFailure(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	entry, exists := rl.entries[ip]
	if !exists {
		if len(rl.entries) >= rl.config.MaxEntries {
			rl.guillotine()
		}
		entry = &ipEntry{}
		rl.entries[ip] = entry
	}
	entry.lastSeen = now
	if !entry.blockedAt.IsZero() {
		return
	}
	entry.attempts++
	if entry.attempts >= rl.config.MaxAttempts {
		entry.blockedAt = now
	}
}

// guillotine randomly wipes 10% of the map if we've hit our limit.
func (rl *IPRateLimiter) guillotine() {
	limit := rl.config.MaxEntries / 10
	count := 0
	for k := range rl.entries {
		delete(rl.entries, k)
		count++
		if count >= limit {
			break
		}
	}
}

// RecordFailure counts a failed sign-in from the request's client. Call it
// when the credentials were wrong, not for other errors; once a client
// reaches MaxAttempts, BasicIPRateLimiter refuses it for BlockDuration.
func (rl *IPRateLimiter) RecordFailure(r *http.Request) {
	rl.recordFailure(clientAddress(r))
}

// BasicIPRateLimiter refuses requests from a blocked client with OnBlocked.
// It does not count requests: page loads and the form's own requests are not
// sign-in attempts, so the login form reports failures with RecordFailure.
func (rl *IPRateLimiter) BasicIPRateLimiter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rl.blocked(clientAddress(r)) {
			rl.config.OnBlocked(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientAddress is the address the request came from.
func clientAddress(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
