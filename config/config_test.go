package config

import "testing"

func TestNewIridiumConfigEnablesInternalLogging(t *testing.T) {
	cfg := NewIridiumConfig()
	if !cfg.EnableInternalLogging {
		t.Fatal("expected internal logging to be enabled by default")
	}
}
