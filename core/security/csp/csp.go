package csp

import (
	"context"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func Nonce(ctx context.Context) string {
	val, ok := ctx.Value(ctxkeys.NonceKey).(string)
	if !ok || val == "" {
		return ""
	}
	return val
}

// HTMXNonce returns the request nonce only when the strict CSP build is active.
// Keeping the decision here lets the regular build retain its existing markup.
func HTMXNonce(ctx context.Context) string {
	if config.Config == nil || !config.Config.CSPMode {
		return ""
	}
	return Nonce(ctx)
}

// HTMXNonceAttrs returns the nonce attribute used by hx-csp on trusted
// server-rendered elements.
func HTMXNonceAttrs(ctx context.Context) templ.Attributes {
	nonce := HTMXNonce(ctx)
	if nonce == "" {
		return nil
	}
	return templ.Attributes{"hx-nonce": nonce}
}

// WithHTMXNonce copies attributes that contain htmx bindings and stamps them
// with the current request nonce in CSP mode. The copy prevents a render from
// mutating reusable or request-resolved attribute maps.
func WithHTMXNonce(ctx context.Context, attrs templ.Attributes) templ.Attributes {
	nonce := HTMXNonce(ctx)
	if nonce == "" || !containsHTMXAttribute(attrs) {
		return attrs
	}
	return withNonce(attrs, nonce)
}

// WithRequiredHTMXNonce copies attributes and stamps the current request nonce
// when the element has HTMX bindings declared outside the attribute map.
func WithRequiredHTMXNonce(ctx context.Context, attrs templ.Attributes) templ.Attributes {
	nonce := HTMXNonce(ctx)
	if nonce == "" {
		return attrs
	}
	return withNonce(attrs, nonce)
}


func withNonce(attrs templ.Attributes, nonce string) templ.Attributes {
	stamped := make(templ.Attributes, len(attrs)+1)
	for key, value := range attrs {
		stamped[key] = value
	}
	stamped["hx-nonce"] = nonce
	return stamped
}

func containsHTMXAttribute(attrs templ.Attributes) bool {
	for key := range attrs {
		if len(key) >= 3 && key[:3] == "hx-" {
			return true
		}
		if len(key) >= 4 && key[:4] == "data-hx-" {
			return true
		}
		if len(key) >= 4 && key[:4] == ":hx-" {
			return true
		}
	}
	return false
}
