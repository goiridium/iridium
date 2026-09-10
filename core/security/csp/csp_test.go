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
