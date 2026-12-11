package config

import (
	"context"
	"sync"

	"github.com/goiridium/iridium/internal/fallback"
)

type contextKey struct{}

// NewContext returns ctx carrying cfg, the config of the app ctx belongs to.
// An app's requests carry its config already, and its Context gives one to
// code outside them.
func NewContext(ctx context.Context, cfg *IridiumConfig) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, contextKey{}, cfg)
}

// From returns the config of the app ctx belongs to: the one the app gives
// its requests, or a job's context through the app's Context. A context that
// belongs to no app (a component rendered on its own in a test) gets the
// defaults, with production settings; don't change them.
func From(ctx context.Context) *IridiumConfig {
	if ctx != nil {
		if cfg, ok := ctx.Value(contextKey{}).(*IridiumConfig); ok && cfg != nil {
			return cfg
		}
	}
	if cfg, ok := fallback.Config().(*IridiumConfig); ok && cfg != nil {
		return cfg
	}
	return defaults()
}

// defaults is the config of a context that belongs to no app.
var defaults = sync.OnceValue(defaultConfig)
