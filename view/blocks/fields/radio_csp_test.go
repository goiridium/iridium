package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/field/components"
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
