package example

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIPRateLimiter_IsAllowed(t *testing.T) {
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

	ip := "192.168.1.1"

	// 1. Threshold Test: Fill up attempts
	for i := 1; i <= 3; i++ {
		if !rl.isAllowed(ip) {
			t.Errorf("Attempt %d should have been allowed", i)
		}
	}

	// 2. Block Test: The 4th attempt should fail
	if rl.isAllowed(ip) {
		t.Error("Attempt 4 should have been blocked")
	}

	// 3. Recovery Test: Wait for BlockDuration to expire
	time.Sleep(600 * time.Millisecond)
	if !rl.isAllowed(ip) {
		t.Error("Should be allowed again after block duration expires")
	}
}

func TestIPRateLimiter_Guillotine(t *testing.T) {
	cfg := IPRateLimiterConfig{
		MaxAttempts: 5,
		MaxEntries:  100, // Small limit for testing
		Window:      1 * time.Minute,
	}
	rl := NewIPRateLimiter(cfg)

	// Fill the limiter to capacity
	for i := 0; i < 100; i++ {
		rl.isAllowed(fmt.Sprintf("1.1.1.%d", i))
	}

	if len(rl.entries) != 100 {
		t.Errorf("Expected 100 entries, got %d", len(rl.entries))
	}

	// Adding one more should trigger guillotine
	rl.isAllowed("2.2.2.2")

	// Guillotine removes 10% (10 entries).
	// 100 - 10 (removed) + 1 (new one) = 91
	if len(rl.entries) != 91 {
		t.Errorf("Expected 91 entries after guillotine, got %d", len(rl.entries))
	}
}

func TestIPRateLimiter_Middleware(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{
		MaxAttempts: 1,
		Window:      1 * time.Minute,
		OnBlocked: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		},
	})

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := rl.BasicIPRateLimiter(nextHandler)

	// Create request with IP:Port format
	req := httptest.NewRequest("POST", "/login", nil)
	req.RemoteAddr = "1.2.3.4:1234"

	// First request - 200 OK
	w1 := httptest.NewRecorder()
	middleware.ServeHTTP(w1, req)
	if w1.Code != http.StatusOK {
		t.Errorf("First request should pass, got %d", w1.Code)
	}

	// Second request - 429 Too Many Requests
	w2 := httptest.NewRecorder()
	middleware.ServeHTTP(w2, req)
	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("Second request should be blocked, got %d", w2.Code)
	}
}
