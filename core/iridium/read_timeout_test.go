package iridium

import (
	"net/http"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
)

// ReadTimeout covers a whole request body, so an app taking large uploads
// over slow links must be able to raise it; the default stays 30 seconds.
func TestServerReadTimeoutComesFromTheConfig(t *testing.T) {
	cfg := config.New()
	if got := newServer(http.NewServeMux(), &IridiumApp{Config: cfg}).ReadTimeout; got != 30*time.Second {
		t.Errorf("default ReadTimeout %v, want 30s", got)
	}
	cfg.ReadTimeout = 10 * time.Minute
	server := newServer(http.NewServeMux(), &IridiumApp{Config: cfg})
	if server.ReadTimeout != 10*time.Minute {
		t.Errorf("configured ReadTimeout %v, want 10m", server.ReadTimeout)
	}
	if server.ReadHeaderTimeout != 10*time.Second {
		t.Errorf("ReadHeaderTimeout %v, want the headers still bounded at 10s", server.ReadHeaderTimeout)
	}
}
