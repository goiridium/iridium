package csp

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
)

// NewNonce returns a random nonce, for a page or for markup sent to one.
func NewNonce() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("could not generate random nonce: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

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
	if !config.From(ctx).CSPMode {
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

// AlpineJSON encodes v as JSON for a value written inside an Alpine
// expression, such as x-data="component(<json>)". Before Alpine 3.17 the
// expression parser of Alpine's CSP build decoded only \n, \t, \r, \\ and the
// quote in strings, so encoding/json's \u0026, \u003c and \u003e for &, < and
// > arrived as the text "u0026"; the bundled Alpine decodes every \u escape.
// Writing those characters as they are keeps the output short and readable by
// either: templ escapes the attribute when it renders, so they need no JSON
// escape, and line and paragraph separators are written as they are, which
// JavaScript strings allow.
func AlpineJSON(v any) (string, error) {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return "", err
	}
	encoded := strings.TrimSuffix(out.String(), "\n")
	if !strings.Contains(encoded, `\u202`) {
		return encoded, nil
	}
	// encoding/json always escapes U+2028 and U+2029. Walk the escapes so a
	// literal backslash (written as \\) is never mistaken for one.
	var unescaped strings.Builder
	for i := 0; i < len(encoded); i++ {
		if encoded[i] != '\\' || i+1 >= len(encoded) {
			unescaped.WriteByte(encoded[i])
			continue
		}
		switch rest := encoded[i:]; {
		case strings.HasPrefix(rest, `\u2028`):
			unescaped.WriteRune('\u2028')
			i += 5
		case strings.HasPrefix(rest, `\u2029`):
			unescaped.WriteRune('\u2029')
			i += 5
		default:
			unescaped.WriteString(encoded[i : i+2])
			i++
		}
	}
	return unescaped.String(), nil
}

func withNonce(attrs templ.Attributes, nonce string) templ.Attributes {
	stamped := make(templ.Attributes, len(attrs)+1)
	for key, value := range attrs {
		stamped[key] = value
	}
	stamped["hx-nonce"] = nonce
	return stamped
}

// containsHTMXAttribute reports whether attrs holds an attribute hx-csp gates:
// hx-* or htmx's default data-hx-* prefix, written directly or bound through
// Alpine (:hx-post, x-bind:hx-post), since htmx processes the bound value.
func containsHTMXAttribute(attrs templ.Attributes) bool {
	for key := range attrs {
		name := strings.TrimPrefix(key, "x-bind:")
		name = strings.TrimPrefix(name, ":")
		if strings.HasPrefix(name, "hx-") || strings.HasPrefix(name, "data-hx-") {
			return true
		}
	}
	return false
}
