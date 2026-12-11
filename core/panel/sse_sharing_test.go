package panel

import (
	"context"
	"net/http"
	"testing"

	"github.com/goiridium/iridium/network/sse"
)

// Each panel made its own broker, replacing the one notifications went
// through, so only the last panel's pages received them. An app's panels
// share its broker, and a panel served without an app has one of its own.
func TestAnAppsPanelsShareItsBroker(t *testing.T) {
	// Panels built directly (rather than with New) need no header views;
	// registerSSE only touches baseMux, path, sseMiddleware, appContext and
	// SSEBroker.
	appBroker := sse.NewBroker()
	app := func(ctx context.Context) context.Context { return sse.NewContext(ctx, appBroker) }
	admin := (&Panel{baseMux: http.NewServeMux(), path: "/admin"}).AppContext(app)
	public := (&Panel{baseMux: http.NewServeMux(), path: "/public"}).AppContext(app)
	admin.registerSSE()
	public.registerSSE()
	if admin.SSEBroker != appBroker || public.SSEBroker != appBroker {
		t.Error("the app's panels stream on another broker than the app's")
	}

	alone := &Panel{baseMux: http.NewServeMux(), path: "/alone"}
	alone.registerSSE()
	t.Cleanup(alone.SSEBroker.Close)
	if alone.SSEBroker == nil || alone.SSEBroker == appBroker {
		t.Error("a panel without an app has no broker of its own")
	}
}
