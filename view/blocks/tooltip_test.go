package blocks

import (
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
)

func TestTooltipDelayMilliseconds(t *testing.T) {
	original := config.Config
	t.Cleanup(func() { config.Config = original })

	tests := []struct {
		name  string
		delay time.Duration
		want  string
	}{
		{name: "configured delay", delay: 750 * time.Millisecond, want: "750"},
		{name: "instant", delay: 0, want: "0"},
		{name: "negative delay", delay: -time.Second, want: "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.Config = config.NewIridiumConfig()
			config.Config.TooltipDelay = tt.delay
			if got := tooltipDelayMilliseconds(); got != tt.want {
				t.Fatalf("expected %s milliseconds, got %s", tt.want, got)
			}
		})
	}
}
