package config_test

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/config"
)

// The config lived in one package-level variable, which the app built last
// replaced. A context carries its app's config, and one that carries none
// gets the defaults, with production settings.
func TestFromReturnsTheConfigItsContextCarries(t *testing.T) {
	north, south := config.New(), config.New()
	north.AppName, south.AppName = "North office", "South office"
	for _, cfg := range []*config.IridiumConfig{north, south} {
		if got := config.From(config.NewContext(context.Background(), cfg)); got != cfg {
			t.Errorf("From(NewContext(ctx, %s)) = %q", cfg.AppName, got.AppName)
		}
	}
	for _, ctx := range []context.Context{nil, context.Background()} {
		if got := config.From(ctx); !got.IsProduction() || got.InternalAsserts() {
			t.Errorf("a context without an app: production %v, asserts %v; want production settings", got.IsProduction(), got.InternalAsserts())
		}
	}
	// A context derived from one with an app keeps it.
	derived, cancel := context.WithCancel(config.NewContext(context.Background(), north))
	defer cancel()
	if got := config.From(derived); got != north {
		t.Errorf("a derived context lost its app's config: %q", got.AppName)
	}
}
