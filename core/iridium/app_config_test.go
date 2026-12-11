package iridium

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
)

// namedApp builds an app called name, in env, with a panel page at
// /admin/docs/guide and a standalone page at /feedback, and returns it and its
// mux.
func namedApp(name string, env config.Env) (*IridiumApp, *http.ServeMux) {
	cfg := keyedConfig()
	cfg.AppName = name
	cfg.AppEnv = env
	mux := http.NewServeMux()
	feedback := form.New[standaloneFeedback](nil).
		Schema(fields.NewInput[standaloneFeedback]("Message"))
	app := NewApp(cfg).
		RegisterPanels(panel.New(mux).ID("admin").Path("admin").PanelItems(
			resource.New[struct{}]("Docs").Pages(pages.NewCustomPanelPage("Guide", "/guide")),
		)).
		RegisterStandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback", feedback))
	app.Initialize(mux)
	return app, mux
}

// Iridium read one package-level config, which the app built last replaced,
// so two apps in one process both ran with the second's settings. Each app's
// requests carry its own: its panels, its standalone pages and its assets.
func TestEachAppsRequestsCarryItsOwnConfig(t *testing.T) {
	previousApp := App
	t.Cleanup(func() { App = previousApp })
	_, north := namedApp("North office", config.EnvProduction)
	_, south := namedApp("South office", config.EnvDevelopment)

	for _, served := range []struct {
		mux         *http.ServeMux
		name, other string
		production  bool
	}{
		{north, "North office", "South office", true},
		{south, "South office", "North office", false},
	} {
		for _, path := range []string{"/admin/docs/guide", "/feedback"} {
			response := httptest.NewRecorder()
			served.mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			body := response.Body.String()
			if response.Code != http.StatusOK || !strings.Contains(body, served.name) || strings.Contains(body, served.other) {
				t.Errorf("%s of %s: %d, want a page named for its own app", path, served.name, response.Code)
			}
		}
		// Assets are compressed (and so vary on Accept-Encoding) only in
		// production.
		asset := httptest.NewRecorder()
		served.mux.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, "/static/assets/css/iridium.css", nil))
		if varies := strings.Contains(asset.Header().Get("Vary"), "Accept-Encoding"); asset.Code != http.StatusOK || varies != served.production {
			t.Errorf("an asset of %s: %d, varies on Accept-Encoding %v, want %v", served.name, asset.Code, varies, served.production)
		}
	}
}

// Code outside a request reaches the app's config through the app's Context.
func TestAppContextCarriesTheAppsConfig(t *testing.T) {
	previousApp := App
	t.Cleanup(func() { App = previousApp })
	app, _ := namedApp("North office", config.EnvProduction)
	if got := config.From(app.Context(context.Background())); got != app.Config {
		t.Fatalf("config.From(app.Context(ctx)) = %p, want the app's config %p", got, app.Config)
	}
}

// A handler of the program's own, on the mux the app serves, gets the app's
// config too: ServeListener gives every request the app.
func TestServeListenerGivesTheProgramsHandlersTheApp(t *testing.T) {
	previousApp := App
	t.Cleanup(func() { App = previousApp })
	app, mux := namedApp("North office", config.EnvTest)
	found := make(chan *config.IridiumConfig, 1)
	mux.HandleFunc("GET /own", func(w http.ResponseWriter, r *http.Request) {
		found <- config.From(r.Context())
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- app.ServeListener(ctx, mux, listener) }()
	t.Cleanup(func() {
		stop()
		select {
		case <-served:
		case <-time.After(10 * time.Second):
			t.Error("ServeListener did not stop")
		}
	})

	response, err := http.Get("http://" + listener.Addr().String() + "/own")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if got := <-found; got != app.Config {
		t.Fatalf("the program's handler read config %p, want the app's %p", got, app.Config)
	}
}
