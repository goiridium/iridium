package example

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/iridiumgo/iridium/i18n"
)

type IPRateLimiterConfig struct {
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

func (rl *IPRateLimiter) isAllowed(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	entry, exists := rl.entries[ip]

	if !exists {
		if len(rl.entries) >= rl.config.MaxEntries {
			rl.guillotine()
		}
		rl.entries[ip] = &ipEntry{attempts: 1, lastSeen: now}
		return true
	}

	entry.lastSeen = now

	// Check if currently blocked
	if !entry.blockedAt.IsZero() {
		if now.Sub(entry.blockedAt) < rl.config.BlockDuration {
			return false
		}
		// Reset after block expiry
		entry.blockedAt = time.Time{}
		entry.attempts = 1
		return true
	}

	entry.attempts++
	if entry.attempts > rl.config.MaxAttempts {
		entry.blockedAt = now
		return false
	}

	return true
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

func (rl *IPRateLimiter) BasicIPRateLimiter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, i18n.T(r.Context(), "errors.internal"), http.StatusInternalServerError)
			return
		}
		if !rl.isAllowed(ip) {
			rl.config.OnBlocked(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
