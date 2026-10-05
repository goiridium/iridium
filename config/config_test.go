package config

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/enum"
)

func TestNewIridiumConfigEnablesInternalLogging(t *testing.T) {
	cfg := NewIridiumConfig()
	if !cfg.EnableInternalLogging {
		t.Fatal("expected internal logging to be enabled by default")
	}
}

func TestAnimationModeDefaultsToFull(t *testing.T) {
	cfg := NewIridiumConfig()

	if got := cfg.GetAnimationMode(); got != enum.AnimationModeFull {
		t.Fatalf("GetAnimationMode() = %q, want %q", got, enum.AnimationModeFull)
	}
}

func TestAnimationModeFallsBackForInvalidValues(t *testing.T) {
	cfg := NewIridiumConfig()
	cfg.AnimationMode = "invalid"

	if got := cfg.GetAnimationMode(); got != enum.AnimationModeFull {
		t.Fatalf("GetAnimationMode() = %q, want %q", got, enum.AnimationModeFull)
	}
}

func TestUnsavedChangesWarningDefaultsToDisabled(t *testing.T) {
	cfg := NewIridiumConfig()
	if cfg.WarnOnUnsavedChanges {
		t.Fatal("expected unsaved-change protection to be disabled by default")
	}
}

func TestInputDebounceDefaultsTo500ms(t *testing.T) {
	cfg := NewIridiumConfig()
	if got := cfg.GetInputDebounceMs(); got != 500 {
		t.Fatalf("GetInputDebounceMs() = %d, want 500", got)
	}
}

func TestInputDebounceUsesConfiguredValue(t *testing.T) {
	cfg := NewIridiumConfig()
	cfg.InputDebounceMs = 750
	if got := cfg.GetInputDebounceMs(); got != 750 {
		t.Fatalf("GetInputDebounceMs() = %d, want 750", got)
	}
}

func TestInputDebounceZeroDisablesDebounce(t *testing.T) {
	cfg := NewIridiumConfig()
	cfg.InputDebounceMs = 0
	if got := cfg.GetInputDebounceMs(); got != 0 {
		t.Fatalf("GetInputDebounceMs() = %d, want 0 (no debounce)", got)
	}
}

func TestCookieSecureForRequest(t *testing.T) {
	boolPtr := func(value bool) *bool {
		return &value
	}
	tests := []struct {
		name     string
		appEnv   string
		target   string
		explicit *bool
		want     bool
	}{
		{name: "development HTTP", appEnv: "development", target: "http://example.com", want: false},
		{name: "production HTTPS", appEnv: "production", target: "https://example.com", want: true},
		{name: "production HTTP", appEnv: "production", target: "http://example.com", want: true},
		// A reverse proxy on the same machine forwards public traffic with a
		// loopback Host (nginx's default), so the Host can't relax Secure.
		{name: "production localhost HTTP", appEnv: "production", target: "http://localhost:3333", want: true},
		{name: "production IPv4 loopback HTTP", appEnv: "production", target: "http://127.0.0.1:3333", want: true},
		{name: "production IPv6 loopback HTTP", appEnv: "production", target: "http://[::1]:3333", want: true},
		{name: "unset loopback HTTP", appEnv: "", target: "http://127.0.0.1:3333", want: true},
		{name: "development localhost HTTP", appEnv: "development", target: "http://localhost:3333", want: false},
		{name: "explicit secure localhost", appEnv: "production", target: "http://localhost:3333", explicit: boolPtr(true), want: true},
		{name: "explicit insecure production", appEnv: "production", target: "https://example.com", explicit: boolPtr(false), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewIridiumConfig()
			cfg.AppEnv = tt.appEnv
			cfg.CookieSecure = tt.explicit
			request := httptest.NewRequest("GET", tt.target, nil)

			if got := cfg.GetCookieSecureForRequest(request); got != tt.want {
				t.Fatalf("GetCookieSecureForRequest() = %t, want %t", got, tt.want)
			}
		})
	}
}
