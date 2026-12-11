package sessionguard

import (
	stdcontext "context"
	"errors"
	"net/http/httptest"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/internal/apptest"
)

// fastLogins drops the sign-in timebox and makes password checks instant for
// the rest of the test: the hash "right" matches the password "right" only.
func fastLogins(t *testing.T) {
	t.Helper()
	previousTimebox, previousCompare := loginTimebox, compareHashAndPassword
	t.Cleanup(func() { loginTimebox, compareHashAndPassword = previousTimebox, previousCompare })
	loginTimebox = func() time.Duration { return 0 }
	compareHashAndPassword = func(hash, password []byte) error {
		if string(hash) == "right" && string(password) == "right" {
			return nil
		}
		return errors.New("mismatch")
	}
}

// throttledApp sets up Login for a production app with one account,
// ada@example.com (password "right"), and the given limits.
func throttledApp(t *testing.T, limits config.LoginThrottle) {
	t.Helper()
	fastLogins(t)
	useLoginUser(t, &loginTestUser{id: "1", identifier: "ada@example.com", passwordHash: "right"}, "production")
	apptest.Config().LoginThrottle = limits
}

func failTimes(t *testing.T, n int, addr, identifier string) {
	t.Helper()
	for i := 1; i <= n; i++ {
		if err := signInFrom(addr, identifier, "wrong"); !errors.Is(err, guard.ErrInvalidCredentials) {
			t.Fatalf("failure %d for %s from %s: %v", i, identifier, addr, err)
		}
	}
}

// In development nothing is throttled, whatever the limits.
func TestLoginThrottleIsOffInDevelopment(t *testing.T) {
	throttledApp(t, config.LoginThrottle{MaxFailures: 1, MaxFailuresPerIdentifier: 1, MaxFailuresPerAddress: 1})
	apptest.Config().AppEnv = config.EnvDevelopment
	failTimes(t, 5, "203.0.113.1:1", "ada@example.com")
	if err := signInFrom("203.0.113.1:1", "ada@example.com", "right"); err != nil {
		t.Fatalf("sign-in in development after failures: %v", err)
	}

	apptest.Config().AppEnv = config.EnvProduction
	apptest.Config().LoginThrottle.Disabled = true
	failTimes(t, 5, "203.0.113.2:1", "ada@example.com")
	if err := signInFrom("203.0.113.2:1", "ada@example.com", "right"); err != nil {
		t.Fatalf("sign-in with throttling disabled after failures: %v", err)
	}
}

// The per-pair limit refuses one identifier from one address; the same
// identifier from another address, and another identifier from the same
// address, still go through. A success clears only its own pair's count.
func TestLoginThrottleCountsIdentifierAndAddressTogether(t *testing.T) {
	throttledApp(t, config.LoginThrottle{MaxFailures: 2, MaxFailuresPerIdentifier: 100, MaxFailuresPerAddress: 100})

	failTimes(t, 2, "203.0.113.5:1", "ada@example.com")
	if err := signInFrom("203.0.113.5:1", "ada@example.com", "right"); !errors.Is(err, guard.ErrTooManyAttempts) {
		t.Fatalf("third sign-in for the pair: %v, want guard.ErrTooManyAttempts", err)
	}
	if err := signInFrom("203.0.113.6:1", "ada@example.com", "right"); err != nil {
		t.Fatalf("the owner signing in from another address: %v", err)
	}
	if err := signInFrom("203.0.113.5:1", "grace@example.com", "wrong"); !errors.Is(err, guard.ErrInvalidCredentials) {
		t.Fatalf("another identifier from the refused address: %v", err)
	}

	failTimes(t, 1, "203.0.113.7:1", "ada@example.com")
	if err := signInFrom("203.0.113.7:1", "ada@example.com", "right"); err != nil {
		t.Fatal(err)
	}
	failTimes(t, 1, "203.0.113.7:1", "ada@example.com")
	if err := signInFrom("203.0.113.7:1", "ada@example.com", "right"); err != nil {
		t.Fatalf("a success did not clear its pair's failures: %v", err)
	}
}

// The identifier's own limit counts its failures from every address, the
// address limit every identifier's from one address; case and surrounding
// spaces don't make a new identifier.
func TestLoginThrottleLimitsIdentifiersAndAddresses(t *testing.T) {
	throttledApp(t, config.LoginThrottle{MaxFailures: 100, MaxFailuresPerIdentifier: 3, MaxFailuresPerAddress: 3})

	failTimes(t, 1, "198.51.100.1:1", "ada@example.com")
	failTimes(t, 1, "198.51.100.2:1", "ADA@example.com")
	failTimes(t, 1, "198.51.100.3:1", " Ada@Example.com ")
	if err := signInFrom("198.51.100.4:1", "ada@example.com", "right"); !errors.Is(err, guard.ErrTooManyAttempts) {
		t.Fatalf("after 3 failures from 3 addresses: %v, want guard.ErrTooManyAttempts", err)
	}

	failTimes(t, 1, "192.0.2.9:1", "a@example.com")
	failTimes(t, 1, "192.0.2.9:2", "b@example.com")
	failTimes(t, 1, "192.0.2.9:3", "c@example.com")
	if err := signInFrom("192.0.2.9:4", "d@example.com", "wrong"); !errors.Is(err, guard.ErrTooManyAttempts) {
		t.Fatalf("after 3 identifiers failed from one address: %v, want guard.ErrTooManyAttempts", err)
	}
}

// A client can't reset its count by sending X-Forwarded-For itself; behind a
// trusted proxy each forwarded client has its own count.
func TestLoginThrottleReadsForwardedAddressesOnlyFromTrustedProxies(t *testing.T) {
	throttledApp(t, config.LoginThrottle{MaxFailures: 100, MaxFailuresPerIdentifier: 100, MaxFailuresPerAddress: 2})
	apptest.Config().TrustedProxies = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}

	signIn := func(peer, forwardedFor string) error {
		request := httptest.NewRequest("POST", "http://localhost/admin/login", nil)
		request.RemoteAddr = peer
		request.Header.Set("X-Forwarded-For", forwardedFor)
		_, err := appGuard().Login(httptest.NewRecorder(), request, "x@example.com", "wrong")
		return err
	}
	signIn("192.0.2.50:1", "203.0.113.1")
	signIn("192.0.2.50:1", "203.0.113.2")
	if err := signIn("192.0.2.50:1", "203.0.113.3"); !errors.Is(err, guard.ErrTooManyAttempts) {
		t.Fatalf("a direct client rotating X-Forwarded-For: %v, want guard.ErrTooManyAttempts", err)
	}

	signIn("10.0.0.2:1", "203.0.113.20")
	signIn("10.0.0.2:1", "203.0.113.20")
	if err := signIn("10.0.0.2:1", "203.0.113.21"); !errors.Is(err, guard.ErrInvalidCredentials) {
		t.Fatalf("another client behind the trusted proxy: %v, want guard.ErrInvalidCredentials", err)
	}
	if err := signIn("10.0.0.3:1", "198.51.100.1, 203.0.113.20"); !errors.Is(err, guard.ErrTooManyAttempts) {
		t.Fatalf("the refused client adding an address to X-Forwarded-For: %v, want guard.ErrTooManyAttempts", err)
	}
}

// Sign-ins sent together all used to reach a password check before the
// first failure counted; each is now counted from the moment it starts.
func TestLoginThrottleCountsSignInsInProgress(t *testing.T) {
	throttledApp(t, config.LoginThrottle{MaxFailures: 3})
	var checks atomic.Int32
	release := make(chan struct{})
	compareHashAndPassword = func([]byte, []byte) error {
		checks.Add(1)
		<-release
		return errors.New("mismatch")
	}

	var wg sync.WaitGroup
	var refused atomic.Int32
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if errors.Is(signInFrom("203.0.113.40:1", "ada@example.com", "wrong"), guard.ErrTooManyAttempts) {
				refused.Add(1)
			}
		}()
	}
	deadline := time.Now().Add(5 * time.Second)
	for refused.Load() < 7 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	close(release)
	wg.Wait()
	if got := checks.Load(); got != 3 {
		t.Fatalf("%d of 10 parallel sign-ins reached a password check, want MaxFailures (3)", got)
	}
}

// MaxConcurrentChecks caps the password checks running at once, for unknown
// identifiers as for known ones; a sign-in waiting for its turn gives up
// when its client goes away.
func TestLoginThrottleCapsConcurrentPasswordChecks(t *testing.T) {
	throttledApp(t, config.LoginThrottle{MaxConcurrentChecks: 2, Disabled: true})
	var running, most atomic.Int32
	compareHashAndPassword = func([]byte, []byte) error {
		n := running.Add(1)
		for {
			m := most.Load()
			if n <= m || most.CompareAndSwap(m, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		running.Add(-1)
		return errors.New("mismatch")
	}

	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			identifier := "ada@example.com"
			if i%2 == 0 {
				identifier = "nobody@example.com"
			}
			signInFrom("203.0.113.60:1", identifier, "wrong")
		}()
	}
	wg.Wait()
	if got := most.Load(); got != 2 {
		t.Fatalf("at most %d password checks ran at once, want 2", got)
	}

	// With both slots taken, a sign-in whose client leaves stops waiting.
	hold := make(chan struct{})
	compareHashAndPassword = func([]byte, []byte) error {
		<-hold
		return errors.New("mismatch")
	}
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			signInFrom("203.0.113.61:1", "ada@example.com", "wrong")
		}()
	}
	for {
		if _, slots := appGuard().loginState(apptest.Config()); len(slots) == 2 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	requestCtx, cancel := stdcontext.WithCancel(stdcontext.Background())
	cancel()
	request := httptest.NewRequest("POST", "http://localhost/admin/login", nil).WithContext(requestCtx)
	if _, err := appGuard().Login(httptest.NewRecorder(), request, "ada@example.com", "wrong"); !errors.Is(err, stdcontext.Canceled) {
		t.Errorf("a sign-in whose client left while waiting: %v, want context.Canceled", err)
	}
	close(hold)
	wg.Wait()
}

// Development has no sign-in limits at all: the cap on concurrent password
// checks made a sign-in wait, then refused it, as in production. Production
// keeps the cap.
func TestConcurrentPasswordChecksAreCappedOnlyOutsideDevelopment(t *testing.T) {
	for _, tc := range []struct {
		appEnv string
		most   int32
	}{{"development", 4}, {"production", 1}} {
		t.Run(tc.appEnv, func(t *testing.T) {
			throttledApp(t, config.LoginThrottle{MaxConcurrentChecks: 1, Disabled: true})
			apptest.Config().AppEnv, _ = config.ParseEnv(tc.appEnv)
			// Each check waits briefly for the other three to be running.
			var running, most atomic.Int32
			compareHashAndPassword = func([]byte, []byte) error {
				n := running.Add(1)
				defer running.Add(-1)
				for {
					m := most.Load()
					if n <= m || most.CompareAndSwap(m, n) {
						break
					}
				}
				deadline := time.Now().Add(200 * time.Millisecond)
				for running.Load() < 4 && time.Now().Before(deadline) {
					time.Sleep(time.Millisecond)
				}
				return errors.New("mismatch")
			}
			errs := make(chan error, 4)
			var wg sync.WaitGroup
			for range 4 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					errs <- signInFrom("203.0.113.70:1", "ada@example.com", "wrong")
				}()
			}
			wg.Wait()
			close(errs)
			for err := range errs {
				if !errors.Is(err, guard.ErrInvalidCredentials) {
					t.Errorf("a sign-in answered %v, want guard.ErrInvalidCredentials", err)
				}
			}
			if got := most.Load(); got != tc.most {
				t.Errorf("at most %d password checks ran at once, want %d", got, tc.most)
			}
		})
	}
}

var _ user.WithPassword = (*loginTestUser)(nil)

// The failure counts were the process's: one app's failed sign-ins blocked
// the same account and address in another app (another test) until its
// config was set up again. Each guard keeps its own.
func TestEachGuardCountsItsOwnFailures(t *testing.T) {
	throttledApp(t, config.LoginThrottle{MaxFailures: 2})
	ada := &loginTestUser{id: "1", identifier: "ada@example.com", passwordHash: "right"}
	failTimes(t, 2, "203.0.113.70:1", "ada@example.com")
	if err := signInFrom("203.0.113.70:1", "ada@example.com", "right"); !errors.Is(err, guard.ErrTooManyAttempts) {
		t.Fatalf("the blocked pair signed in: %v", err)
	}

	other := New(accounts(ada))
	request := httptest.NewRequest("POST", "http://localhost/admin/login", nil)
	request.RemoteAddr = "203.0.113.70:1"
	if _, err := other.Login(httptest.NewRecorder(), request, "ada@example.com", "right"); err != nil {
		t.Fatalf("another app's guard refused the pair the first one blocked: %v", err)
	}
}
