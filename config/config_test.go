package config

import (
	"testing"
	"time"
)

func TestNewIridiumConfigDefaultsTooltipDelay(t *testing.T) {
	cfg := NewIridiumConfig()
	if cfg.TooltipDelay != 500*time.Millisecond {
		t.Fatalf("expected a 500ms tooltip delay, got %s", cfg.TooltipDelay)
	}
}
