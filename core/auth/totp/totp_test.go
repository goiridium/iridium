package totp

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

// rfcSecret is the SHA-1 key of RFC 6238's test vectors, base32.
var rfcSecret = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))

// The codes are RFC 6238's SHA-1 test vectors, cut to six digits.
func TestCodeMatchesTheRFCVectors(t *testing.T) {
	for unix, want := range map[int64]string{
		59:          "287082",
		1111111109:  "081804",
		1111111111:  "050471",
		1234567890:  "005924",
		2000000000:  "279037",
		20000000000: "353130",
	} {
		got, err := Code(rfcSecret, time.Unix(unix, 0))
		if err != nil || got != want {
			t.Errorf("Code at %d = %q, %v; want %q", unix, got, err, want)
		}
	}
}

func TestValidateAcceptsTheNeighbouringWindowsOnly(t *testing.T) {
	now := time.Unix(1234567890, 0)
	for _, tc := range []struct {
		at   time.Duration
		want bool
	}{{0, true}, {-Period, true}, {Period, true}, {-2 * Period, false}, {2 * Period, false}} {
		code, _ := Code(rfcSecret, now.Add(tc.at))
		if got := Validate(code, rfcSecret, now); got != tc.want {
			t.Errorf("a code from %v away: Validate = %v, want %v", tc.at, got, tc.want)
		}
	}
	if !Validate("005 924", rfcSecret, now) {
		t.Error("a code typed with a space was refused")
	}
	for _, bad := range []string{"", "00592", "0059245", "abcdef", "005925"} {
		if Validate(bad, rfcSecret, now) {
			t.Errorf("Validate(%q) accepted", bad)
		}
	}
	if Validate("005924", "not base32!", now) {
		t.Error("a code was accepted against a malformed secret")
	}
}

func TestGenerateSecretRoundTrips(t *testing.T) {
	secret, err := GenerateSecret()
	if err != nil || len(secret) != 32 {
		t.Fatalf("GenerateSecret = %q, %v", secret, err)
	}
	now := time.Now()
	code, err := Code(strings.ToLower(secret), now)
	if err != nil || !Validate(code, secret, now) {
		t.Fatalf("a code from a new secret didn't validate: %q, %v", code, err)
	}
	uri := URI("Acme Admin", "ada@example.com", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/Acme%20Admin:ada@example.com?") || !strings.Contains(uri, "secret="+secret) {
		t.Errorf("URI = %s", uri)
	}
}

// A code stays valid for its window: without a guard, one seen over a
// shoulder or in a log could be used again within it.
func TestReplayGuardRefusesACodeUsedBefore(t *testing.T) {
	now := time.Unix(1234567890, 0)
	code, _ := Code(rfcSecret, now)
	counter, ok := Match(code, rfcSecret, now)
	if !ok || counter != 1234567890/30 {
		t.Fatalf("Match = %d, %v", counter, ok)
	}
	g := NewReplayGuard()
	if !g.Use("7", counter) {
		t.Fatal("the first use was refused")
	}
	if g.Use("7", counter) || g.Use("7", counter-1) {
		t.Fatal("a code used before, or an earlier one, was accepted")
	}
	if !g.Use("8", counter) || !g.Use("7", counter+1) {
		t.Fatal("another account's code, or a later code, was refused")
	}
}
