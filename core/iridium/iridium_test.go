package iridium

import (
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/config"
)

func TestFrontendURL(t *testing.T) {
	tests := []struct {
		name string
		host string
		port string
		want string
	}{
		{name: "local host", host: "localhost", port: "3333", want: "http://localhost:3333"},
		{name: "IPv4 wildcard", host: "0.0.0.0", port: "3333", want: "http://localhost:3333"},
		{name: "IPv6 wildcard", host: "::", port: "3333", want: "http://localhost:3333"},
		{name: "IPv6 address", host: "::1", port: "3333", want: "http://[::1]:3333"},
		{name: "https on port 443", host: "example.com", port: "443", want: "https://example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := frontendURL(tt.host, tt.port); got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

// Serve used to os.Exit(1) when it could not start. Host applications may run
// Serve in a goroutine and recover from UI failures; os.Exit bypassed that
// recover and every deferred cleanup, killing the whole process. A realistic
// trigger is a service starting before its network interface has the
// configured address. Serve must fail with a recoverable panic instead.
func TestServeFailsWithRecoverablePanicInsteadOfExiting(t *testing.T) {
	cases := map[string]struct{ host, port string }{
		"invalid port": {host: "127.0.0.1", port: "not-a-port"},
		// TEST-NET-1 is never assigned to a local interface, so every bind in
		// the fallback range fails, like an interface that is not up yet.
		"address not available": {host: "192.0.2.1", port: "3333"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cfg := config.NewIridiumConfig()
			cfg.AppHost = tc.host
			cfg.AppPort = tc.port
			cfg.ShowStartupBanner = false
			cfg.EnableInternalLogging = false

			defer func() {
				recovered := recover()
				err, ok := recovered.(error)
				if !ok || err == nil {
					t.Fatalf("expected Serve to panic with an error, got %#v", recovered)
				}
			}()
			Serve(http.NewServeMux(), &IridiumApp{Config: cfg})
			t.Fatal("Serve returned without serving")
		})
	}
}
