package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/field/components"
)

func TestRadioStampsOptionHTMXAttributesInCSPMode(t *testing.T) {
	previousConfig := config.Config
	config.Config = &config.IridiumConfig{CSPMode: true}
	t.Cleanup(func() { config.Config = previousConfig })

	radio := components.NewRadioConcrete("Status").
		Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{Key: "active", Value: "Active"},
		})).
		OptionAttributes(map[string]templ.Attributes{
			"active": {"hx-post": "/status/active"},
		})
	ctx := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	var rendered bytes.Buffer

	if err := NewRadio(radio).Component().Render(ctx, &rendered); err != nil {
		t.Fatalf("render radio: %v", err)
	}
	markup := rendered.String()
	if !strings.Contains(markup, `hx-post="/status/active"`) || !strings.Contains(markup, `hx-nonce="request-nonce"`) {
		t.Fatalf("expected option HTMX attributes to carry the request nonce, got %s", markup)
	}
}

// htmx 4's default attribute prefix is data-hx-, and hx-csp strips those
// attributes too when the element has no page nonce.
func TestRadioStampsDataPrefixedHTMXAttributesInCSPMode(t *testing.T) {
	previousConfig := config.Config
	config.Config = &config.IridiumConfig{CSPMode: true}
	t.Cleanup(func() { config.Config = previousConfig })

	radio := components.NewRadioConcrete("Status").
		Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{Key: "active", Value: "Active"},
			{Key: "paused", Value: "Paused"},
		})).
		OptionAttributes(map[string]templ.Attributes{
			"active": {"data-hx-post": "/status/active"},
			"paused": {"x-bind:hx-post": "statusRoute('paused')"},
		})
	ctx := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	var rendered bytes.Buffer

	if err := NewRadio(radio).Component().Render(ctx, &rendered); err != nil {
		t.Fatalf("render radio: %v", err)
	}
	markup := rendered.String()
	if got := strings.Count(markup, `hx-nonce="request-nonce"`); got != 2 {
		t.Fatalf("expected both options to carry the request nonce, found %d in %s", got, markup)
	}
}
