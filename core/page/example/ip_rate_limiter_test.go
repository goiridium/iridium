package example

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

// failFrom records a failed sign-in from ip.
func failFrom(rl *IPRateLimiter, ip string) {
	_, done := rl.begin(ip)
	done(true)
}

func TestIPRateLimiterBlocksAfterMaxFailures(t *testing.T) {
	cfg := IPRateLimiterConfig{
		MaxAttempts:   3,
		Window:        1 * time.Minute,
		BlockDuration: 500 * time.Millisecond,
		MaxEntries:    10,
		OnBlocked: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		},
	}
	rl := NewIPRateLimiter(cfg)
	t.Cleanup(rl.Stop)

	ip := "192.168.1.1"
	for failure := 1; failure < 3; failure++ {
		failFrom(rl, ip)
		if rl.blocked(ip) {
			t.Fatalf("blocked after %d failures, want 3", failure)
		}
	}
	failFrom(rl, ip)
	if !rl.blocked(ip) {
		t.Fatal("not blocked after 3 failures")
	}

	time.Sleep(600 * time.Millisecond)
	if rl.blocked(ip) {
		t.Error("still blocked after the block duration")
	}
}

// A full table makes room for a new address by dropping the one whose last
// failure is oldest.
func TestIPRateLimiterEvictsTheOldestAddressWhenFull(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts:   5,
		MaxEntries:    100,
		Window:        time.Minute,
		BlockDuration: time.Minute,
	})
	t.Cleanup(rl.Stop)

	for i := 0; i < 100; i++ {
		failFrom(rl, fmt.Sprintf("1.1.1.%d", i))
	}
	if len(rl.entries) != 100 {
		t.Fatalf("tracking %d addresses, want 100", len(rl.entries))
	}

	failFrom(rl, "2.2.2.2")
	if len(rl.entries) != 100 {
		t.Errorf("tracking %d addresses after one more, want 100", len(rl.entries))
	}
	if _, ok := rl.entries["1.1.1.0"]; ok {
		t.Error("the address with the oldest failure was kept")
	}
	if _, ok := rl.entries["2.2.2.2"]; !ok {
		t.Error("the new address was not tracked")
	}
}

// Fresh addresses filling the table must not lift a block: an attacker with
// many addresses (an IPv6 range, a botnet) could otherwise clear their own.
func TestIPRateLimiterKeepsBlocksWhenTheTableIsFull(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts:   2,
		Window:        time.Minute,
		BlockDuration: time.Minute,
		MaxEntries:    10,
		OnBlocked:     refuseWith429,
	})
	t.Cleanup(rl.Stop)

	attacker := newLimiterClient(rl, "198.51.100.66:1000")
	attacker.fail()
	attacker.fail()
	if !attacker.refused() {
		t.Fatal("2 failures did not block the address")
	}
	for i := 0; i < 200; i++ {
		newLimiterClient(rl, fmt.Sprintf("10.0.%d.%d:1000", i/250, i%250)).fail()
	}
	if !attacker.refused() {
		t.Fatal("200 fresh addresses filling the table lifted the attacker's block")
	}
	if len(rl.entries) > 10 {
		t.Errorf("tracking %d addresses, over MaxEntries 10", len(rl.entries))
	}

	// With every tracked address blocked, a new one goes uncounted rather
	// than taking a block's place.
	full := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts:   1,
		Window:        time.Minute,
		BlockDuration: time.Minute,
		MaxEntries:    3,
		OnBlocked:     refuseWith429,
	})
	t.Cleanup(full.Stop)
	blocked := []*limiterClient{
		newLimiterClient(full, "192.0.2.1:1000"),
		newLimiterClient(full, "192.0.2.2:1000"),
		newLimiterClient(full, "192.0.2.3:1000"),
	}
	for _, client := range blocked {
		client.fail()
	}
	newLimiterClient(full, "192.0.2.4:1000").fail()
	for _, client := range blocked {
		if !client.refused() {
			t.Errorf("%s was unblocked by a new address", client.addr)
		}
	}
}

// limiterClient drives an IPRateLimiter over HTTP as one client address,
// optionally through a proxy that sends forwardedFor.
type limiterClient struct {
	limiter      *IPRateLimiter
	handler      http.Handler
	addr         string
	forwardedFor string
}

func newLimiterClient(limiter *IPRateLimiter, addr string) *limiterClient {
	return &limiterClient{
		limiter: limiter,
		handler: limiter.BasicIPRateLimiter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})),
		addr: addr,
	}
}

func (c *limiterClient) request() *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/login", nil)
	r.RemoteAddr = c.addr
	if c.forwardedFor != "" {
		r.Header.Set("X-Forwarded-For", c.forwardedFor)
	}
	return r
}

// behind returns a client reaching the limiter through proxy, which sends
// forwardedFor.
func behind(limiter *IPRateLimiter, proxy, forwardedFor string) *limiterClient {
	client := newLimiterClient(limiter, proxy)
	client.forwardedFor = forwardedFor
	return client
}

// Behind a trusted proxy each client is counted by the address the proxy
// forwards, not by the proxy's own: otherwise one client's failures block
// every user of the site. Addresses a client adds to X-Forwarded-For itself,
// and the header from a peer that isn't a trusted proxy, are ignored.
func TestIPRateLimiterCountsTheClientBehindATrustedProxy(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts:    2,
		Window:         time.Minute,
		BlockDuration:  time.Minute,
		MaxEntries:     20,
		OnBlocked:      refuseWith429,
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
	})
	t.Cleanup(rl.Stop)

	guesser := behind(rl, "10.0.0.2:5000", "203.0.113.5")
	guesser.fail()
	guesser.fail()
	if !guesser.refused() {
		t.Fatal("a client behind the proxy was not blocked after 2 failures")
	}
	if behind(rl, "10.0.0.2:5001", "203.0.113.6").refused() {
		t.Fatal("another client behind the same proxy was blocked by the first one's failures")
	}
	if !behind(rl, "10.0.0.3:5000", "198.51.100.1, 203.0.113.5").refused() {
		t.Error("the blocked client got through by adding an address to X-Forwarded-For")
	}
	if !behind(rl, "10.0.0.2:5000", "203.0.113.5, 10.0.0.9").refused() {
		t.Error("the blocked client got through a second trusted proxy")
	}

	direct := behind(rl, "192.0.2.50:4000", "203.0.113.77")
	direct.fail()
	direct.fail()
	if !newLimiterClient(rl, "192.0.2.50:4001").refused() {
		t.Error("a peer that is not a trusted proxy was counted by the address it claimed")
	}
	if behind(rl, "10.0.0.2:5002", "203.0.113.77").refused() {
		t.Error("an address a direct peer claimed in X-Forwarded-For was blocked")
	}
}

// fail records a failed sign-in from the client.
func (c *limiterClient) fail() {
	_, done := c.limiter.Begin(c.request())
	done(true)
}

// refused reports whether the limiter refuses the client's next request.
func (c *limiterClient) refused() bool {
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, c.request())
	return rec.Code == http.StatusTooManyRequests
}

func refuseWith429(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusTooManyRequests)
}

// Window bounds how long a failure counts: a client that fails now and then,
// never MaxAttempts times within a window, is not blocked, however long it
// keeps doing so.
func TestIPRateLimiterForgetsFailuresOlderThanTheWindow(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts:   3,
		Window:        400 * time.Millisecond,
		BlockDuration: time.Minute,
		MaxEntries:    10,
		OnBlocked:     refuseWith429,
	})
	t.Cleanup(rl.Stop)

	slow := newLimiterClient(rl, "203.0.113.20:1000")
	for failure := 1; failure <= 5; failure++ {
		slow.fail()
		if slow.refused() {
			t.Fatalf("blocked after failure %d, though no 3 failures fell within 400ms of each other", failure)
		}
		time.Sleep(250 * time.Millisecond)
	}

	fast := newLimiterClient(rl, "203.0.113.21:1000")
	for failure := 1; failure <= 3; failure++ {
		fast.fail()
	}
	if !fast.refused() {
		t.Fatal("3 failures within the window did not block the client")
	}
}

// The middleware refuses a blocked client without counting requests itself.
func TestIPRateLimiterMiddlewareRefusesBlockedClients(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts:   1,
		Window:        1 * time.Minute,
		BlockDuration: time.Minute,
		MaxEntries:    10,
		OnBlocked: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		},
	})
	t.Cleanup(rl.Stop)
	middleware := rl.BasicIPRateLimiter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	request := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "1.2.3.4:1234"
		rec := httptest.NewRecorder()
		middleware.ServeHTTP(rec, req)
		return rec
	}

	for i := 1; i <= 3; i++ {
		if got := request().Code; got != http.StatusOK {
			t.Fatalf("request %d without a failure = %d, want 200", i, got)
		}
	}
	failed := httptest.NewRequest(http.MethodPost, "/login", nil)
	failed.RemoteAddr = "1.2.3.4:5678"
	_, done := rl.Begin(failed)
	done(true)
	if got := request().Code; got != http.StatusTooManyRequests {
		t.Fatalf("request after the limit of failures = %d, want 429", got)
	}
}

// Settings left at zero take the defaults: a zero Window used to crash the
// process from the cleanup goroutine (time.NewTicker(0)), a zero MaxEntries
// left every failure uncounted and a nil OnBlocked panicked on a blocked
// request.
func TestIPRateLimiterFillsInUnsetSettings(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{MaxAttempts: 2})
	t.Cleanup(rl.Stop)
	time.Sleep(20 * time.Millisecond) // let the cleanup goroutine start

	client := newLimiterClient(rl, "203.0.113.30:1000")
	client.fail()
	if client.refused() {
		t.Fatal("blocked after 1 failure, want MaxAttempts 2")
	}
	client.fail()
	rec := httptest.NewRecorder()
	client.handler.ServeHTTP(rec, client.request())
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request after 2 failures = %d, want 429", rec.Code)
	}
}

// An IPv6 host usually has a whole /64 to itself, so the limiter counts the
// /64: rotating through its addresses must not reset the count.
func TestIPRateLimiterCountsAnIPv6ClientByItsSlash64(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts:   3,
		Window:        time.Minute,
		BlockDuration: time.Minute,
		MaxEntries:    10,
		OnBlocked:     refuseWith429,
	})
	t.Cleanup(rl.Stop)

	for _, addr := range []string{"[2001:db8:1:2::1]:4000", "[2001:db8:1:2::2]:4000", "[2001:db8:1:2:ffff::3]:4000"} {
		newLimiterClient(rl, addr).fail()
	}
	if !newLimiterClient(rl, "[2001:db8:1:2:abcd::9]:4000").refused() {
		t.Fatal("3 failures from one /64 did not block it")
	}
	if newLimiterClient(rl, "[2001:db8:1:3::1]:4000").refused() {
		t.Fatal("a neighbouring /64 was blocked")
	}
}
