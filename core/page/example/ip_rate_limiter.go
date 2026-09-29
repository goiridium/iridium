package example

import (
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/iridiumgo/iridium/i18n"
)

// IPRateLimiterConfig configures an IPRateLimiter.
type IPRateLimiterConfig struct {
	// MaxAttempts is how many failed sign-ins a client address may make
	// within Window before it is blocked.
	MaxAttempts int
	// Window is how long a failed sign-in counts against its address.
	Window time.Duration
	// BlockDuration is how long a blocked address is refused.
	BlockDuration time.Duration
	// MaxEntries caps how many addresses are tracked at once.
	MaxEntries int
	// OnBlocked answers a request from a blocked address.
	OnBlocked func(w http.ResponseWriter, r *http.Request)
	// TrustedProxies are the reverse proxies and load balancers in front of
	// the app; write a single address as a /32 or /128 prefix. A request from
	// one of them is counted against the client it forwards: the rightmost
	// address in X-Forwarded-For that isn't itself a trusted proxy. Without
	// them every request is counted against its direct peer, so behind a
	// proxy all clients share its address and one client's failures block
	// everyone.
	TrustedProxies []netip.Prefix
}

// DefaultConfig is what NewDefaultIPRateLimiter, and so UserLoginPage, use.
var DefaultConfig = defaultLimits()

func defaultLimits() IPRateLimiterConfig {
	return IPRateLimiterConfig{
		MaxAttempts:   10,
		Window:        10 * time.Minute,
		BlockDuration: 15 * time.Minute,
		MaxEntries:    5000,
		OnBlocked: func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, i18n.T(r.Context(), "errors.too_many_attempts"), http.StatusTooManyRequests)
		},
	}
}

type ipEntry struct {
	// failures holds the times of the address's failed sign-ins within the
	// window, oldest first.
	failures []time.Time
	// pending counts the address's sign-ins begun and not yet done.
	pending   int
	blockedAt time.Time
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
// cleanup goroutine. Settings left at zero get the values of a fresh
// DefaultConfig. Call Stop() to halt the goroutine when the limiter is
// no longer needed (shutdown, hot reload, test teardown); otherwise it
// runs until process exit.
func NewIPRateLimiter(cfg IPRateLimiterConfig) *IPRateLimiter {
	defaults := defaultLimits()
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = defaults.MaxAttempts
	}
	if cfg.Window <= 0 {
		cfg.Window = defaults.Window
	}
	if cfg.BlockDuration <= 0 {
		cfg.BlockDuration = defaults.BlockDuration
	}
	if cfg.MaxEntries <= 0 {
		cfg.MaxEntries = defaults.MaxEntries
	}
	if cfg.OnBlocked == nil {
		cfg.OnBlocked = defaults.OnBlocked
	}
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
				if rl.expired(entry, now) {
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
	if rl.blockInForce(entry, time.Now()) {
		return true
	}
	entry.blockedAt = time.Time{}
	return false
}

func (rl *IPRateLimiter) blockInForce(entry *ipEntry, now time.Time) bool {
	return !entry.blockedAt.IsZero() && now.Sub(entry.blockedAt) < rl.config.BlockDuration
}

// expired reports whether an entry no longer affects its address: no sign-in
// in progress, no block in force and no failure within the window.
func (rl *IPRateLimiter) expired(entry *ipEntry, now time.Time) bool {
	if entry.pending > 0 || rl.blockInForce(entry, now) {
		return false
	}
	return len(entry.failures) == 0 || now.Sub(entry.failures[len(entry.failures)-1]) >= rl.config.Window
}

// dropOldFailures forgets the entry's failures that have left the window.
func (rl *IPRateLimiter) dropOldFailures(entry *ipEntry, now time.Time) {
	recent := entry.failures[:0]
	for _, at := range entry.failures {
		if now.Sub(at) < rl.config.Window {
			recent = append(recent, at)
		}
	}
	entry.failures = recent
}

// begin reserves a sign-in attempt for ip, as Begin describes.
func (rl *IPRateLimiter) begin(ip string) (ok bool, done func(failed bool)) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	entry, exists := rl.entries[ip]
	if !exists {
		if !rl.makeRoom(now) {
			return true, func(bool) {}
		}
		entry = &ipEntry{}
		rl.entries[ip] = entry
	}
	if rl.blockInForce(entry, now) {
		return false, func(bool) {}
	}
	entry.blockedAt = time.Time{}
	rl.dropOldFailures(entry, now)
	if len(entry.failures)+entry.pending >= rl.config.MaxAttempts {
		return false, func(bool) {}
	}

	// While pending, the entry is neither expired nor evicted, so done can
	// keep using it.
	entry.pending++
	var once sync.Once
	return true, func(failed bool) {
		once.Do(func() {
			rl.mu.Lock()
			defer rl.mu.Unlock()
			entry.pending--
			if failed {
				rl.fail(entry, time.Now())
			}
		})
	}
}

// fail counts a failed sign-in, blocking the address once MaxAttempts
// failures fall within one Window.
func (rl *IPRateLimiter) fail(entry *ipEntry, now time.Time) {
	if rl.blockInForce(entry, now) {
		return
	}
	entry.blockedAt = time.Time{}
	rl.dropOldFailures(entry, now)
	entry.failures = append(entry.failures, now)
	if len(entry.failures) >= rl.config.MaxAttempts {
		entry.blockedAt = now
		entry.failures = nil
	}
}

// makeRoom frees a place for a new address when MaxEntries are tracked: it
// drops the entries that have expired, or else the address whose last failure
// is oldest. It never drops a block in force, so fresh addresses can't lift
// one, nor an address with a sign-in in progress; when every entry is one of
// those, it reports false and the new address goes uncounted.
func (rl *IPRateLimiter) makeRoom(now time.Time) bool {
	if len(rl.entries) < rl.config.MaxEntries {
		return true
	}
	oldestIP := ""
	var oldest time.Time
	for ip, entry := range rl.entries {
		if rl.expired(entry, now) {
			delete(rl.entries, ip)
			continue
		}
		if entry.pending > 0 || rl.blockInForce(entry, now) {
			continue
		}
		last := entry.failures[len(entry.failures)-1]
		if oldestIP == "" || last.Before(oldest) {
			oldestIP, oldest = ip, last
		}
	}
	if len(rl.entries) < rl.config.MaxEntries {
		return true
	}
	if oldestIP == "" {
		return false
	}
	delete(rl.entries, oldestIP)
	return true
}

// Begin reserves a sign-in attempt for the request's client, before its
// password is checked, and reports whether it may go ahead: not while the
// client is blocked, or has MaxAttempts sign-ins failed within the window or
// still in progress. A password check takes a while, so sign-ins sent at the
// same time would otherwise all pass before the first failure counted. When
// the check is over, call done with whether the credentials were wrong (not
// for other errors); after MaxAttempts failures, BasicIPRateLimiter refuses
// the client for BlockDuration.
func (rl *IPRateLimiter) Begin(r *http.Request) (ok bool, done func(failed bool)) {
	return rl.begin(rl.clientAddress(r))
}

// BasicIPRateLimiter refuses requests from a blocked client with OnBlocked.
// It does not count requests: page loads and the form's own requests are not
// sign-in attempts, so the login form counts its sign-ins with Begin.
func (rl *IPRateLimiter) BasicIPRateLimiter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rl.blocked(rl.clientAddress(r)) {
			rl.config.OnBlocked(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientAddress is the address of the request's client: its direct peer, or
// when that is a trusted proxy, the client the proxies forwarded.
func (rl *IPRateLimiter) clientAddress(r *http.Request) string {
	peer, ok := parseAddress(r.RemoteAddr)
	if !ok {
		return r.RemoteAddr
	}
	client := peer
	if rl.trustedProxy(client) {
		// Each proxy appends the address it received the request from, so
		// the client is the rightmost address that isn't a trusted proxy.
		// Anything left of it was written by the client and can't be trusted.
		hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		for i := len(hops) - 1; i >= 0; i-- {
			hop, ok := parseAddress(strings.TrimSpace(hops[i]))
			if !ok {
				break
			}
			client = hop
			if !rl.trustedProxy(hop) {
				break
			}
		}
	}
	// An IPv6 host usually has a whole /64 to itself, so the /64 is counted
	// as one client; otherwise it could step through its addresses.
	if client.Is6() {
		if prefix, err := client.WithZone("").Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return client.String()
}

func (rl *IPRateLimiter) trustedProxy(addr netip.Addr) bool {
	for _, prefix := range rl.config.TrustedProxies {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// parseAddress reads an IP address with or without a port.
func parseAddress(s string) (netip.Addr, bool) {
	if addrPort, err := netip.ParseAddrPort(s); err == nil {
		return addrPort.Addr().Unmap(), true
	}
	if addr, err := netip.ParseAddr(s); err == nil {
		return addr.Unmap(), true
	}
	return netip.Addr{}, false
}
