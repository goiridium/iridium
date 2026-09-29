// Package throttle counts failed sign-ins per key (a client address, an
// account, or the two together) and refuses further sign-ins for a key that
// has had too many. LoginUser uses it; see docs/authentication.md.
package throttle

import (
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// Limits are the settings every key of a Begin shares.
type Limits struct {
	// Window is how long a failure counts against its key.
	Window time.Duration
	// BlockDuration is how long a key that reached its limit is refused.
	BlockDuration time.Duration
	// MaxEntries caps how many keys are tracked at once.
	MaxEntries int
}

// Key is one count a sign-in is charged to.
type Key struct {
	// Name identifies the count. Keys of different kinds must not share names.
	Name string
	// Max is how many failures the key may have within the window before it
	// is refused for the block duration. A key with Max 0 or less is not
	// counted.
	Max int
	// ClearOnSuccess forgets the key's failures when a sign-in succeeds.
	ClearOnSuccess bool
}

// Outcome is how a sign-in begun with Begin ended.
type Outcome int

const (
	// Neither leaves the counts as they were: the sign-in ended for another
	// reason than its credentials (an error, a timeout).
	Neither Outcome = iota
	// Failed counts a failure against every key.
	Failed
	// Succeeded clears the failures of the keys marked ClearOnSuccess.
	Succeeded
)

type entry struct {
	// failures holds the times of the key's failures within the window,
	// oldest first.
	failures []time.Time
	// pending counts the key's sign-ins begun and not yet done.
	pending   int
	blockedAt time.Time
	// seq orders entries by creation, so the older of two otherwise equal
	// entries makes room first.
	seq uint64
}

// Limiter counts failures in a table bounded by Limits.MaxEntries. It is safe
// for concurrent use. The zero value is not usable; call New.
type Limiter struct {
	mu        sync.Mutex
	entries   map[string]*entry
	lastSweep time.Time
	created   uint64
	now       func() time.Time
}

// New returns an empty limiter.
func New() *Limiter {
	return &Limiter{entries: make(map[string]*entry), now: time.Now}
}

// Begin reserves a sign-in against each key before its password is checked,
// and reports whether it may go ahead: not while any key is blocked or has Max
// failures within the window, counting the sign-ins still in progress as
// failures. A password check takes a while, so sign-ins sent together would
// otherwise all pass before the first failure counted. When the sign-in is
// over, call done with its outcome; after a refusal, done does nothing.
func (l *Limiter) Begin(limits Limits, keys ...Key) (ok bool, done func(Outcome)) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(limits, now)
	for _, key := range keys {
		if key.Max <= 0 {
			continue
		}
		e, exists := l.entries[key.Name]
		if !exists {
			continue
		}
		if l.blockInForce(e, limits, now) {
			return false, func(Outcome) {}
		}
		e.blockedAt = time.Time{}
		l.dropOldFailures(e, limits, now)
		if len(e.failures)+e.pending >= key.Max {
			return false, func(Outcome) {}
		}
	}

	type reservation struct {
		key   Key
		entry *entry
	}
	reserved := make([]reservation, 0, len(keys))
	for _, key := range keys {
		if key.Max <= 0 {
			continue
		}
		e, exists := l.entries[key.Name]
		if !exists {
			if e = l.newEntry(key.Name, limits, now); e == nil {
				// Every tracked key is blocked: this one goes uncounted
				// rather than taking a block's place.
				continue
			}
		}
		e.pending++
		reserved = append(reserved, reservation{key: key, entry: e})
	}

	var once sync.Once
	return true, func(outcome Outcome) {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			now := l.now()
			for _, r := range reserved {
				e := r.entry
				e.pending--
				if current := l.entries[r.key.Name]; current != e {
					// The entry made room for another key while the sign-in
					// ran; a failure still counts, on the key's entry now.
					if outcome != Failed {
						continue
					}
					if e = current; e == nil {
						if e = l.newEntry(r.key.Name, limits, now); e == nil {
							continue
						}
					}
				}
				switch {
				case outcome == Failed:
					l.fail(e, r.key.Max, limits, now)
				case outcome == Succeeded && r.key.ClearOnSuccess:
					e.failures = nil
				}
			}
		})
	}
}

// newEntry adds an entry for name, making room for it when the table is full;
// nil when there is no room.
func (l *Limiter) newEntry(name string, limits Limits, now time.Time) *entry {
	if !l.makeRoom(limits, now) {
		return nil
	}
	l.created++
	e := &entry{seq: l.created}
	l.entries[name] = e
	return e
}

func (l *Limiter) blockInForce(e *entry, limits Limits, now time.Time) bool {
	return !e.blockedAt.IsZero() && now.Sub(e.blockedAt) < limits.BlockDuration
}

// expired reports whether an entry no longer affects its key: no sign-in in
// progress, no block in force and no failure within the window.
func (l *Limiter) expired(e *entry, limits Limits, now time.Time) bool {
	if e.pending > 0 || l.blockInForce(e, limits, now) {
		return false
	}
	return len(e.failures) == 0 || now.Sub(e.failures[len(e.failures)-1]) >= limits.Window
}

// dropOldFailures forgets the entry's failures that have left the window.
func (l *Limiter) dropOldFailures(e *entry, limits Limits, now time.Time) {
	recent := e.failures[:0]
	for _, at := range e.failures {
		if now.Sub(at) < limits.Window {
			recent = append(recent, at)
		}
	}
	e.failures = recent
}

// fail counts a failure, blocking the key once it has max failures within
// the window.
func (l *Limiter) fail(e *entry, max int, limits Limits, now time.Time) {
	if l.blockInForce(e, limits, now) {
		return
	}
	e.blockedAt = time.Time{}
	l.dropOldFailures(e, limits, now)
	e.failures = append(e.failures, now)
	if len(e.failures) >= max {
		e.blockedAt = now
		e.failures = nil
	}
}

// sweep drops the expired entries once per window, so keys seen once don't
// stay in the table until it fills.
func (l *Limiter) sweep(limits Limits, now time.Time) {
	if now.Sub(l.lastSweep) < limits.Window {
		return
	}
	l.lastSweep = now
	for name, e := range l.entries {
		if l.expired(e, limits, now) {
			delete(l.entries, name)
		}
	}
}

// makeRoom frees a place for a new key when MaxEntries are tracked: it drops
// the expired entries, or else the key whose last failure is oldest, a key
// with only sign-ins in progress first (the oldest of them first), so a flood
// of sign-ins held open can't fill the table and leave new keys uncounted. A
// failure of a sign-in whose entry was dropped still counts (see Begin). It
// never drops a block in force, so fresh keys can't lift one; when every
// entry is blocked it reports false.
func (l *Limiter) makeRoom(limits Limits, now time.Time) bool {
	if len(l.entries) < limits.MaxEntries {
		return true
	}
	oldestName := ""
	var oldest time.Time
	var oldestSeq uint64
	for name, e := range l.entries {
		if l.expired(e, limits, now) {
			delete(l.entries, name)
			continue
		}
		if l.blockInForce(e, limits, now) {
			continue
		}
		var last time.Time
		if len(e.failures) > 0 {
			last = e.failures[len(e.failures)-1]
		}
		if oldestName == "" || last.Before(oldest) || last.Equal(oldest) && e.seq < oldestSeq {
			oldestName, oldest, oldestSeq = name, last, e.seq
		}
	}
	if len(l.entries) < limits.MaxEntries {
		return true
	}
	if oldestName == "" {
		return false
	}
	delete(l.entries, oldestName)
	return true
}

// ClientAddress is the address of the request's client: its direct peer, or
// when that is one of the trusted proxies, the client the proxies forwarded
// (the rightmost X-Forwarded-For address that isn't itself a trusted proxy).
// An IPv6 client is its /64, since a host usually has a whole /64 to itself.
func ClientAddress(r *http.Request, trustedProxies []netip.Prefix) string {
	peer, ok := parseAddress(r.RemoteAddr)
	if !ok {
		return r.RemoteAddr
	}
	client := peer
	if trusted(client, trustedProxies) {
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
			if !trusted(hop, trustedProxies) {
				break
			}
		}
	}
	if client.Is6() {
		if prefix, err := client.WithZone("").Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return client.String()
}

func trusted(addr netip.Addr, proxies []netip.Prefix) bool {
	for _, prefix := range proxies {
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
