package iridium

import "testing"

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
