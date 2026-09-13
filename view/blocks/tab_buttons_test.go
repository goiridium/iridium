package blocks

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/config"
	coreblocks "github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func TestTabButtonsStampOptionHTMXAttributesInCSPMode(t *testing.T) {
	previousConfig := config.Config
	config.Config = &config.IridiumConfig{CSPMode: true}
	t.Cleanup(func() { config.Config = previousConfig })

	tabs := coreblocks.NewTabButtonsConcrete().
		Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{Key: "schedule", Value: "Schedule"},
		})).
		OptionAttributes(map[string]templ.Attributes{
			"schedule": {"hx-get": "/schedule"},
		})
	ctx := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	var rendered bytes.Buffer

	if err := NewTabButtons(tabs).Component().Render(ctx, &rendered); err != nil {
		t.Fatalf("render tab buttons: %v", err)
	}
	markup := rendered.String()
	if !strings.Contains(markup, `hx-get="/schedule"`) || !strings.Contains(markup, `hx-nonce="request-nonce"`) {
		t.Fatalf("expected option HTMX attributes to carry the request nonce, got %s", markup)
	}
}
