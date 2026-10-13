package panel_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/routes"
	networkRoutes "github.com/iridiumgo/iridium/network/routes"
)

// A panel header action whose route can't be built for the request resolved
// to a nil action, and the panel listed it anyway: the navigation panicked
// rendering it (the page's layout, the sidebar refresh). It is now left out,
// and the panel's other header actions still show.
func TestPanelLeavesOutHeaderActionsThatCannotResolve(t *testing.T) {
	defaults.RegisterDefaultViews()
	broken := panel.NewHeaderAction("export").Callback(func(*ctxAction.Action) error { return nil })
	broken.SetSlugResolver(func(string) routes.SlugResolver {
		return func(context.CustomContext) (string, error) { return "", errors.New("no such route value") }
	})
	working := panel.NewHeaderAction("refresh-cache").Callback(func(*ctxAction.Action) error { return nil })
	mux := http.NewServeMux()
	panel.NewPanel(mux).Path("admin").
		HeaderActions(broken, working).
		PanelItems(pagepanel.NewCustomPanelPage("Reports", "reports")).
		RegisterRoutes()

	response := httptest.NewRecorder()
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("rendering the navigation panicked: %v", recovered)
			}
		}()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin"+networkRoutes.NavRoute, nil))
	}()
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "refresh-cache") {
		t.Fatalf("status %d; want the navigation with the header action that resolves (body %.200q)", response.Code, response.Body.String())
	}
}

// panel.NewHeaderAction carried "TODO - double check that resolver!". Its
// resolver (resolvers.ActionResolver, as a page's header actions use) renders
// the button and serves the action's route: a click runs the callback.
func TestPanelHeaderActionsRunTheirCallback(t *testing.T) {
	defaults.RegisterDefaultViews()
	ran := false
	refresh := panel.NewHeaderAction("refresh-cache").Callback(func(*ctxAction.Action) error {
		ran = true
		return nil
	})
	mux := http.NewServeMux()
	panel.NewPanel(mux).Path("admin").
		HeaderActions(refresh).
		PanelItems(pagepanel.NewCustomPanelPage("Reports", "reports")).
		RegisterRoutes()

	request := httptest.NewRequest(http.MethodPost, "/admin"+networkRoutes.DefaultHeaderActionsPrefix+"refresh-cache", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if !ran {
		t.Fatalf("the header action's callback didn't run: status %d, body %.200q", response.Code, response.Body.String())
	}
}
