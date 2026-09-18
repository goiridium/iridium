package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
)

func TestDisabledSwitchDoesNotSubmitItsHiddenFalseFallback(t *testing.T) {
	var output bytes.Buffer
	component := NewSwitch(components.NewSwitchConcrete("enabled").Disabled()).Component()
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("render switch: %v", err)
	}

	markup := output.String()
	if !strings.Contains(markup, `type="hidden"`) || !strings.Contains(markup, `value="false" disabled`) {
		t.Fatalf("disabled switch fallback remained successful: %s", markup)
	}
}
