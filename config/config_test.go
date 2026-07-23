package config

import (
	"net/http/httptest"
	"testing"
)

func TestNewIridiumConfigEnablesInternalLogging(t *testing.T) {
	cfg := NewIridiumConfig()
	if !cfg.EnableInternalLogging {
		t.Fatal("expected internal logging to be enabled by default")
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
		{name: "production localhost HTTP", appEnv: "production", target: "http://localhost:3333", want: false},
		{name: "production IPv4 loopback HTTP", appEnv: "production", target: "http://127.0.0.1:3333", want: false},
		{name: "production IPv6 loopback HTTP", appEnv: "production", target: "http://[::1]:3333", want: false},
		{name: "production private IPv4 HTTP", appEnv: "production", target: "http://192.168.1.20:3333", want: false},
		{name: "production private IPv6 HTTP", appEnv: "production", target: "http://[fd12:3456:789a::20]:3333", want: false},
		{name: "production link-local IPv4 HTTP", appEnv: "production", target: "http://169.254.10.20:3333", want: false},
		{name: "production public IPv4 HTTP", appEnv: "production", target: "http://203.0.113.20:3333", want: true},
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
