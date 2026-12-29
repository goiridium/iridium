package iridium

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
)

// namedApp builds an app called name, in env, with a panel page at
// /admin/docs/guide and a standalone page at /feedback, and returns it and its
// mux.
func namedApp(t testing.TB, name string, env config.Env) (*IridiumApp, *http.ServeMux) {
	cfg := keyedConfig()
	cfg.AppName = name
	cfg.AppEnv = env
	mux := http.NewServeMux()
	feedback := form.New[standaloneFeedback](nil).
		Schema(fields.NewInput[standaloneFeedback]("Message"))
	app := newTestApp(t, cfg).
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
	_, north := namedApp(t, "North office", config.EnvProduction)
	_, south := namedApp(t, "South office", config.EnvDevelopment)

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

// A MaxLength over what a form holds of one value stops the app that serves the
// form, by that app's own limits, wherever the form is.
func TestAFormsMaxLengthIsCheckedAgainstItsAppsLimits(t *testing.T) {
	notes := func() *form.FormDefinitionResolvable[standaloneFeedback] {
		return form.New[standaloneFeedback](nil).
			Schema(fields.NewTextArea[standaloneFeedback]("Message").MaxLength(100_000))
	}
	inPanel := func(p pages.IPanelPage) func(*IridiumApp, *http.ServeMux) {
		return func(app *IridiumApp, mux *http.ServeMux) {
			app.RegisterPanels(panel.New(mux).ID("admin").Path("admin").PanelItems(resource.New[struct{}]("Docs").Pages(p)))
		}
	}
	for name, add := range map[string]func(*IridiumApp, *http.ServeMux){
		"a standalone page": func(app *IridiumApp, _ *http.ServeMux) {
			app.RegisterStandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback", notes()))
		},
		"a panel's page": inPanel(pages.NewPanelFormPage[standaloneFeedback]("Feedback", "feedback", notes())),
		"an action's modal": inPanel(pages.NewPanelFormPage[standaloneFeedback]("Feedback", "feedback", form.New[standaloneFeedback](nil)).
			HeaderActions(page.NewHeaderAction[standaloneFeedback]("Write").ModalForm(notes()))),
	} {
		start := func(limit int) (stopped string) {
			defer func() {
				if reason := recover(); reason != nil {
					stopped = fmt.Sprint(reason)
				}
			}()
			cfg := keyedConfig()
			cfg.FormStateLimits.MaxStringBytes = limit
			mux := http.NewServeMux()
			app := newTestApp(t, cfg)
			add(app, mux)
			app.Initialize(mux)
			return ""
		}
		if stopped := start(64 << 10); !strings.Contains(stopped, `"Message" has MaxLength(100000)`) {
			t.Errorf("%s: with the default limit the app stopped with %q, want it to name the field", name, stopped)
		}
		if stopped := start(100_000); stopped != "" {
			t.Errorf("%s: with a limit of 100,000 bytes the app stopped with %q", name, stopped)
		}
	}
}

// Code outside a request reaches the app's config through the app's Context.
func TestAppContextCarriesTheAppsConfig(t *testing.T) {
	app, _ := namedApp(t, "North office", config.EnvProduction)
	if got := config.From(app.Context(context.Background())); got != app.Config {
		t.Fatalf("config.From(app.Context(ctx)) = %p, want the app's config %p", got, app.Config)
	}
}

// A handler of the program's own, on the mux the app serves, gets the app's
// config too: ServeListener gives every request the app.
func TestServeListenerGivesTheProgramsHandlersTheApp(t *testing.T) {
	app, mux := namedApp(t, "North office", config.EnvTest)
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
