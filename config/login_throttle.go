package config

import (
	"runtime"
	"time"
)

// LoginThrottle limits sign-ins through LoginUser, second-factor checks,
// password reset requests and links, and sign-ups; see
// docs/authentication.md.
// A setting left at zero takes its default, and a negative limit turns that
// limit off. None of these limits apply when AppEnv is a development value.
type LoginThrottle struct {
	// Disabled turns the failure limits off. The cap on concurrent password
	// checks (MaxConcurrentChecks) still applies.
	Disabled bool
	// MaxFailures is how many failed sign-ins one identifier may have from
	// one client address within Window before sign-ins for that identifier
	// from that address are refused for BlockDuration. A successful sign-in
	// clears the count. Default 5.
	MaxFailures int
	// MaxFailuresPerIdentifier counts an identifier's failures from every
	// address, against guessing one account's password from many addresses.
	// Reaching it refuses the identifier from every address, its owner's
	// included, until the block ends. Default 50.
	MaxFailuresPerIdentifier int
	// MaxFailuresPerAddress counts a client address's failures for every
	// identifier, against one client trying many accounts. Behind a reverse
	// proxy, list the proxy in TrustedProxies: otherwise every client shares
	// its address, and so this limit. Default 100.
	MaxFailuresPerAddress int
	// Window is how long a failure counts. Default 15 minutes.
	Window time.Duration
	// BlockDuration is how long a reached limit refuses sign-ins. Default 15
	// minutes.
	BlockDuration time.Duration
	// MaxEntries caps how many identifiers, addresses and pairs of them are
	// tracked in memory at once. When the table is full the oldest entry that
	// isn't blocked makes room. Default 10000.
	MaxEntries int
	// MaxConcurrentChecks caps the password checks running at once: each
	// keeps a CPU busy for about a quarter of a second. A sign-in waits up to
	// 10 seconds for its turn, then is refused with ErrTooManyAttempts.
	// Default GOMAXPROCS; a negative value removes the cap. It applies with
	// Disabled too, but not in development.
	MaxConcurrentChecks int
	// MaxSecondFactorFailures is how many wrong second-factor codes one
	// account may have, from every address, within Window before its
	// second-factor checks are refused for BlockDuration. A six-digit code
	// has a million values, so keep it low. A success clears the count.
	// Default 5.
	MaxSecondFactorFailures int
	// MaxResetRequests is how many password reset links one identifier may
	// ask for within Window, against filling someone's inbox. Further
	// requests are refused for BlockDuration. MaxFailuresPerAddress also
	// counts each request. Default 3.
	MaxResetRequests int
	// MaxSignUpsPerAddress is how many sign-ups one client address may
	// submit within Window, against scripted account creation and the
	// password hashing each costs. Default 5.
	MaxSignUpsPerAddress int
}

// GetLoginThrottle returns LoginThrottle with its defaults filled in.
func (c *IridiumConfig) GetLoginThrottle() LoginThrottle {
	var t LoginThrottle
	if c != nil {
		t = c.LoginThrottle
	}
	t.MaxFailures = limitOrDefault(t.MaxFailures, 5)
	t.MaxFailuresPerIdentifier = limitOrDefault(t.MaxFailuresPerIdentifier, 50)
	t.MaxFailuresPerAddress = limitOrDefault(t.MaxFailuresPerAddress, 100)
	if t.Window <= 0 {
		t.Window = 15 * time.Minute
	}
	if t.BlockDuration <= 0 {
		t.BlockDuration = 15 * time.Minute
	}
	if t.MaxEntries <= 0 {
		t.MaxEntries = 10000
	}
	t.MaxConcurrentChecks = limitOrDefault(t.MaxConcurrentChecks, runtime.GOMAXPROCS(0))
	t.MaxSecondFactorFailures = limitOrDefault(t.MaxSecondFactorFailures, 5)
	t.MaxSignUpsPerAddress = limitOrDefault(t.MaxSignUpsPerAddress, 5)
	t.MaxResetRequests = limitOrDefault(t.MaxResetRequests, 3)
	return t
}

// limitOrDefault returns value, def when it is zero, or 0 (no limit) when it
// is negative.
func limitOrDefault(value, def int) int {
	switch {
	case value < 0:
		return 0
	case value == 0:
		return def
	}
	return value
}
