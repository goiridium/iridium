package csp

import (
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func TestWithHTMXNonceStampsOnlyHTMXAttributes(t *testing.T) {
	previousConfig := config.Config
	config.Config = &config.IridiumConfig{CSPMode: true}
	t.Cleanup(func() { config.Config = previousConfig })

	requestContext := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	attrs := templ.Attributes{
		"class":   "action",
		"hx-post": "/save",
	}

	stamped := WithHTMXNonce(requestContext, attrs)

	if stamped["hx-nonce"] != "request-nonce" {
		t.Fatalf("expected request nonce, got %v", stamped["hx-nonce"])
	}
	if _, exists := attrs["hx-nonce"]; exists {
		t.Fatal("expected reusable attributes to remain unchanged")
	}

	plain := templ.Attributes{"class": "action"}
	if got := WithHTMXNonce(requestContext, plain); got["hx-nonce"] != nil {
		t.Fatalf("expected non-HTMX attributes to remain unmodified, got %v", got)
	}
}

func TestWithHTMXNonceIsInactiveOutsideCSPMode(t *testing.T) {
	previousConfig := config.Config
	config.Config = &config.IridiumConfig{}
	t.Cleanup(func() { config.Config = previousConfig })

	requestContext := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	attrs := templ.Attributes{"hx-get": "/records"}

	if got := WithHTMXNonce(requestContext, attrs); got["hx-nonce"] != nil {
		t.Fatalf("expected no nonce outside CSP mode, got %v", got["hx-nonce"])
	}
}

func TestWithRequiredHTMXNonceOverridesUntrustedNonce(t *testing.T) {
	previousConfig := config.Config
	config.Config = &config.IridiumConfig{CSPMode: true}
	t.Cleanup(func() { config.Config = previousConfig })

	requestContext := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	attrs := templ.Attributes{
		"class":    "action",
		"hx-nonce": "untrusted-nonce",
	}

	stamped := WithRequiredHTMXNonce(requestContext, attrs)

	if stamped["hx-nonce"] != "request-nonce" {
		t.Fatalf("expected request nonce to override supplied nonce, got %v", stamped["hx-nonce"])
	}
	if attrs["hx-nonce"] != "untrusted-nonce" {
		t.Fatal("expected reusable attributes to remain unchanged")
	}
}

// Alpine's CSP build decodes only \n, \t, \r, \\ and the quote in string
// literals, so AlpineJSON may use no other escape for what it can write raw.
func TestAlpineJSONUsesOnlyEscapesTheCSPParserDecodes(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{"html characters", "R&D <b>", `"R&D <b>"`},
		{"line separators", "a\u2028b\u2029c", "\"a\u2028b\u2029c\""},
		{"a literal backslash-u stays escaped", `a\u2028b`, `"a\\u2028b"`},
		{"quotes and newlines", "say \"hi\"\n", `"say \"hi\"\n"`},
		{"objects", map[string]any{"recordId": "a&b", "observedAt": 3}, `{"observedAt":3,"recordId":"a&b"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := AlpineJSON(test.value)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("AlpineJSON(%q) = %q, want %q", test.value, got, test.want)
			}
		})
	}
	if _, err := AlpineJSON(make(chan int)); err == nil {
		t.Fatal("expected an error for a value JSON can't encode")
	}
}
