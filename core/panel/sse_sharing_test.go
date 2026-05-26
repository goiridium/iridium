package panel

import (
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/network/sse"
)

// TestRegisterSSE_SharesSingleGlobalBroker guards the regression where each
// panel created its own broker via sse.NewBroker(), clobbering the package
// global. Because notification.Notify always dispatches through
// sse.GlobalBroker, only clients connected to the last-registered panel could
// receive notifications. registerSSE must instead create the broker once and
// share it across panels.
func TestRegisterSSE_SharesSingleGlobalBroker(t *testing.T) {
	// Reset global state so the test is deterministic regardless of run order.
	sse.GlobalBroker = nil

	// Construct panels directly (rather than NewPanel) to avoid resolving
	// header views, which aren't registered in this unit test. registerSSE
	// only touches baseMux, path, sseMiddleware and SSEBroker.
	p1 := &Panel{baseMux: http.NewServeMux(), path: "/admin"}
	p2 := &Panel{baseMux: http.NewServeMux(), path: "/public"}

	p1.registerSSE()
	broker := sse.GlobalBroker
	if broker == nil {
		t.Fatal("expected GlobalBroker to be created by the first registerSSE")
	}
	if p1.SSEBroker != broker {
		t.Error("panel 1 should reference the shared global broker")
	}

	p2.registerSSE()
	if sse.GlobalBroker != broker {
		t.Error("second registerSSE must not replace the global broker")
	}
	if p2.SSEBroker != broker {
		t.Error("panel 2 should share the same broker instance as panel 1")
	}
}
