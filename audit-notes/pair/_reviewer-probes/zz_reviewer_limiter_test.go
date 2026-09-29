package example

import (
	"fmt"
	"testing"
	"time"
)

// Reviewer probe: a visitor who comes back more often than once per Window is
// never forgotten, so attempts spread over hours still add up to a block.
func TestReviewerLimiterAttemptsNeverExpireWhileTheIPKeepsComing(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{MaxAttempts: 3, Window: 60 * time.Millisecond, BlockDuration: time.Hour, MaxEntries: 100})
	defer rl.Stop()
	start := time.Now()
	for i := 1; i <= 5; i++ {
		allowed := rl.isAllowed("203.0.113.7")
		t.Logf("request %d at %v: allowed %v", i, time.Since(start).Round(10*time.Millisecond), allowed)
		time.Sleep(45 * time.Millisecond) // under one Window apart, 180 ms in total = 3 windows
	}
}

// Reviewer probe: filling the table with fresh addresses (an IPv6 /64 has
// plenty) makes guillotine drop entries at random, blocked ones included.
func TestReviewerLimiterBlockEvictedByFreshAddresses(t *testing.T) {
	rl := NewIPRateLimiter(IPRateLimiterConfig{MaxAttempts: 1, Window: time.Hour, BlockDuration: time.Hour, MaxEntries: 50})
	defer rl.Stop()
	attacker := "2001:db8::1"
	rl.isAllowed(attacker)
	if rl.isAllowed(attacker) {
		t.Fatal("setup: attacker not blocked")
	}
	for round := 1; round <= 20; round++ {
		for i := 0; i < 50; i++ {
			rl.isAllowed(fmt.Sprintf("2001:db8::%d:%d", round, i+2))
		}
		rl.mu.Lock()
		_, still := rl.entries[attacker]
		rl.mu.Unlock()
		if !still {
			t.Logf("attacker's block evicted after %d rounds of 50 fresh addresses; next attempt allowed: %v", round, rl.isAllowed(attacker))
			return
		}
	}
	t.Log("attacker's block survived 1000 fresh addresses")
}
