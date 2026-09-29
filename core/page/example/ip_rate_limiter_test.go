package example

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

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
		rl.recordFailure(ip)
		if rl.blocked(ip) {
			t.Fatalf("blocked after %d failures, want 3", failure)
		}
	}
	rl.recordFailure(ip)
	if !rl.blocked(ip) {
		t.Fatal("not blocked after 3 failures")
	}

	time.Sleep(600 * time.Millisecond)
	if rl.blocked(ip) {
		t.Error("still blocked after the block duration")
	}
}

func TestIPRateLimiter_Guillotine(t *testing.T) {
	cfg := IPRateLimiterConfig{
		MaxAttempts: 5,
		MaxEntries:  100, // Small limit for testing
		Window:      1 * time.Minute,
	}
	rl := NewIPRateLimiter(cfg)
	t.Cleanup(rl.Stop)

	// Fill the limiter to capacity
	for i := 0; i < 100; i++ {
		rl.recordFailure(fmt.Sprintf("1.1.1.%d", i))
	}

	if len(rl.entries) != 100 {
		t.Errorf("Expected 100 entries, got %d", len(rl.entries))
	}

	// Adding one more should trigger guillotine
	rl.recordFailure("2.2.2.2")

	// Guillotine removes 10% (10 entries).
	// 100 - 10 (removed) + 1 (new one) = 91
	if len(rl.entries) != 91 {
		t.Errorf("Expected 91 entries after guillotine, got %d", len(rl.entries))
	}
}

// limiterClient drives an IPRateLimiter over HTTP as one client address.
type limiterClient struct {
	limiter *IPRateLimiter
	handler http.Handler
	addr    string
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
	return r
}

// fail records a failed sign-in from the client.
func (c *limiterClient) fail() { c.limiter.RecordFailure(c.request()) }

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
	rl.RecordFailure(failed)
	if got := request().Code; got != http.StatusTooManyRequests {
		t.Fatalf("request after the limit of failures = %d, want 429", got)
	}
}
