package csp

import (
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
)

func TestWithHTMXNonceStampsOnlyHTMXAttributes(t *testing.T) {
	previousConfig := apptest.Config()
	apptest.SetConfig(&config.IridiumConfig{CSPMode: true})
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })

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

// hx-csp strips every hx-* and data-hx-* attribute (htmx 4's default prefix)
// on an element without the page nonce, so each spelling needs the nonce,
// including values Alpine binds for htmx to process.
func TestWithHTMXNonceStampsEveryHTMXSpelling(t *testing.T) {
	previousConfig := apptest.Config()
	apptest.SetConfig(&config.IridiumConfig{CSPMode: true})
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	requestContext := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")

	for _, key := range []string{"hx-post", "data-hx-post", ":hx-post", "x-bind:hx-post", ":data-hx-get", "x-bind:data-hx-get", "hx-on:click"} {
		stamped := WithHTMXNonce(requestContext, templ.Attributes{key: "/save"})
		if stamped["hx-nonce"] != "request-nonce" {
			t.Errorf("%s: expected the request nonce, got %v", key, stamped["hx-nonce"])
		}
	}
	for _, key := range []string{"data-x", "x-bind:class", ":class", "data-hxpost", "href"} {
		if stamped := WithHTMXNonce(requestContext, templ.Attributes{key: "value"}); stamped["hx-nonce"] != nil {
			t.Errorf("%s: expected no nonce, got %v", key, stamped["hx-nonce"])
		}
	}
}

func TestWithHTMXNonceIsInactiveOutsideCSPMode(t *testing.T) {
	previousConfig := apptest.Config()
	apptest.SetConfig(&config.IridiumConfig{})
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })

	requestContext := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	attrs := templ.Attributes{"hx-get": "/records"}

	if got := WithHTMXNonce(requestContext, attrs); got["hx-nonce"] != nil {
		t.Fatalf("expected no nonce outside CSP mode, got %v", got["hx-nonce"])
	}
}

func TestWithRequiredHTMXNonceOverridesUntrustedNonce(t *testing.T) {
	previousConfig := apptest.Config()
	apptest.SetConfig(&config.IridiumConfig{CSPMode: true})
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })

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
