package blocks

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	coreblocks "github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
)

func TestTabButtonsStampOptionHTMXAttributesInCSPMode(t *testing.T) {
	previousConfig := apptest.Config()
	apptest.SetConfig(&config.IridiumConfig{CSPMode: true})
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })

	tabs := coreblocks.NewTabButtonsConcrete().
		Options([]collections.Pair[string, string]{
			{Key: "schedule", Value: "Schedule"},
		}).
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
