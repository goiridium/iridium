package throttle

import (
	"fmt"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

// clock is a fake time source for a limiter.
type clock struct{ now time.Time }

func (c *clock) advance(d time.Duration) { c.now = c.now.Add(d) }

func newTestLimiter() (*Limiter, *clock) {
	c := &clock{now: time.Date(2026, 9, 29, 12, 0, 0, 0, time.UTC)}
	l := New()
	l.now = func() time.Time { return c.now }
	return l, c
}

var testLimits = Limits{Window: time.Minute, BlockDuration: time.Minute, MaxEntries: 10}

func fail(l *Limiter, limits Limits, name string, max int) bool {
	ok, done := l.Begin(limits, Key{Name: name, Max: max})
	done(Failed)
	return ok
}

func allowed(l *Limiter, limits Limits, name string, max int) bool {
	ok, done := l.Begin(limits, Key{Name: name, Max: max})
	done(Neither)
	return ok
}

func TestLimiterBlocksAfterMaxFailuresUntilTheBlockEnds(t *testing.T) {
	l, c := newTestLimiter()
	for failure := 1; failure <= 3; failure++ {
		if !fail(l, testLimits, "a", 3) {
			t.Fatalf("refused before failure %d, want 3 allowed", failure)
		}
	}
	if allowed(l, testLimits, "a", 3) {
		t.Fatal("allowed after 3 failures")
	}
	c.advance(time.Minute)
	if !allowed(l, testLimits, "a", 3) {
		t.Fatal("still refused after the block duration")
	}
}

// Window bounds how long a failure counts: a key that fails now and then,
// never Max times within a window, is never blocked.
func TestLimiterForgetsFailuresOlderThanTheWindow(t *testing.T) {
	l, c := newTestLimiter()
	for failure := 1; failure <= 6; failure++ {
		if !fail(l, testLimits, "slow", 3) {
			t.Fatalf("refused at failure %d, though no 3 fell within a minute", failure)
		}
		c.advance(35 * time.Second)
	}
}

// A refusal on one key reserves nothing on the others, and every key of a
// Begin is charged on failure.
func TestLimiterChargesEveryKey(t *testing.T) {
	l, _ := newTestLimiter()
	pair := Key{Name: "pair", Max: 2}
	address := Key{Name: "address", Max: 5}
	for range 2 {
		_, done := l.Begin(testLimits, pair, address)
		done(Failed)
	}
	if ok, _ := l.Begin(testLimits, pair, address); ok {
		t.Fatal("the pair was not refused after 2 failures")
	}
	if got := len(l.entries["address"].failures) + l.entries["address"].pending; got != 2 {
		t.Fatalf("the address holds %d failures and reservations, want 2", got)
	}
}

// A success forgets only the failures of keys marked ClearOnSuccess.
func TestLimiterSuccessClearsOnlyItsOwnKeys(t *testing.T) {
	l, _ := newTestLimiter()
	pair := Key{Name: "pair", Max: 3, ClearOnSuccess: true}
	address := Key{Name: "address", Max: 3}
	_, done := l.Begin(testLimits, pair, address)
	done(Failed)
	_, done = l.Begin(testLimits, pair, address)
	done(Succeeded)
	if n := len(l.entries["pair"].failures); n != 0 {
		t.Errorf("the pair kept %d failures after a success", n)
	}
	if n := len(l.entries["address"].failures); n != 1 {
		t.Errorf("the address has %d failures after a success, want its 1 kept", n)
	}
}

// A full table makes room by dropping the key whose last failure is oldest,
// but never a block in force: fresh keys (a botnet, an IPv6 range) must not
// lift one. When every entry is blocked, a new key goes uncounted.
func TestLimiterKeepsBlocksWhenTheTableIsFull(t *testing.T) {
	l, c := newTestLimiter()
	fail(l, testLimits, "attacker", 1)
	for i := range 50 {
		c.advance(time.Millisecond)
		fail(l, testLimits, fmt.Sprintf("fresh-%d", i), 5)
	}
	if allowed(l, testLimits, "attacker", 1) {
		t.Fatal("fresh keys filling the table lifted a block")
	}
	if len(l.entries) > testLimits.MaxEntries {
		t.Fatalf("tracking %d keys, over MaxEntries", len(l.entries))
	}
	if _, ok := l.entries["fresh-0"]; ok {
		t.Error("the key with the oldest failure was kept")
	}

	full, _ := newTestLimiter()
	small := Limits{Window: time.Minute, BlockDuration: time.Minute, MaxEntries: 2}
	fail(full, small, "b1", 1)
	fail(full, small, "b2", 1)
	if !fail(full, small, "new", 1) {
		t.Fatal("a new key was refused")
	}
	if _, ok := full.entries["new"]; ok {
		t.Error("a new key took a block's place in a full table")
	}
	if allowed(full, small, "b1", 1) || allowed(full, small, "b2", 1) {
		t.Error("a block was lifted by a new key")
	}
}

// Sign-ins held open (each waiting its turn for a password check) used to pin
// their entries: with the table full of them, a new key went uncounted, so
// guesses against it were never refused. Entries with only sign-ins in
// progress now make room.
func TestLimiterSignInsInProgressDoNotPinAFullTable(t *testing.T) {
	l, _ := newTestLimiter()
	for i := range testLimits.MaxEntries {
		l.Begin(testLimits, Key{Name: fmt.Sprintf("held-%d", i), Max: 5}) // never done
	}
	for guess := 1; guess <= 3; guess++ {
		if !fail(l, testLimits, "target", 3) {
			t.Fatalf("guess %d refused early", guess)
		}
	}
	if allowed(l, testLimits, "target", 3) {
		t.Fatal("a table full of sign-ins in progress left a new key uncounted: 3 failures were not blocked")
	}
}

// A sign-in whose entry makes room for others while its password is checked
// still has its failure counted: it used to be recorded on the dropped entry
// and lost, so a guesser flooding the table between guesses was never
// blocked.
func TestLimiterCountsAFailureWhoseEntryWasDropped(t *testing.T) {
	l, _ := newTestLimiter()
	for guess := 1; guess <= 2; guess++ {
		ok, done := l.Begin(testLimits, Key{Name: "target", Max: 2})
		if !ok {
			t.Fatalf("guess %d refused early", guess)
		}
		for i := range 2 * testLimits.MaxEntries {
			l.Begin(testLimits, Key{Name: fmt.Sprintf("flood-%d-%d", guess, i), Max: 5}) // held open
		}
		done(Failed)
	}
	if allowed(l, testLimits, "target", 2) {
		t.Fatal("2 failures were lost to a flood of sign-ins held open")
	}
}

// Keys seen once leave the table after a window, before it fills.
func TestLimiterSweepsExpiredKeys(t *testing.T) {
	l, c := newTestLimiter()
	fail(l, testLimits, "once", 5)
	c.advance(2 * time.Minute)
	allowed(l, testLimits, "other", 5)
	if _, ok := l.entries["once"]; ok {
		t.Fatal("an expired key was kept")
	}
}

func TestClientAddress(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	for _, tc := range []struct {
		name, peer, forwardedFor, want string
	}{
		{"direct peer", "203.0.113.5:4000", "", "203.0.113.5"},
		{"direct peer claiming another address", "203.0.113.5:4000", "198.51.100.1", "203.0.113.5"},
		{"client behind a trusted proxy", "10.0.0.2:4000", "203.0.113.5", "203.0.113.5"},
		{"client-added address ignored", "10.0.0.2:4000", "198.51.100.1, 203.0.113.5", "203.0.113.5"},
		{"two trusted proxies", "10.0.0.2:4000", "203.0.113.5, 10.0.0.9", "203.0.113.5"},
		{"IPv6 counted by its /64", "[2001:db8:1:2::1]:4000", "", "2001:db8:1:2::/64"},
		{"IPv4-mapped IPv6", "[::ffff:203.0.113.5]:4000", "", "203.0.113.5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/login", nil)
			r.RemoteAddr = tc.peer
			if tc.forwardedFor != "" {
				r.Header.Set("X-Forwarded-For", tc.forwardedFor)
			}
			if got := ClientAddress(r, trusted); got != tc.want {
				t.Fatalf("ClientAddress = %q, want %q", got, tc.want)
			}
		})
	}
}
