package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	corePage "github.com/iridiumgo/iridium/core/page"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
)

// Panel header actions, the user menu's actions and a page's header actions
// are replaced by their builders, but every call kept the routes of the
// actions before it: a replaced action was not rendered, yet a POST to its old
// route ran its callback.
func TestReplacedPanelAndPageActionsHaveNoRoute(t *testing.T) {
	defaults.RegisterDefaultViews()
	ran := map[string]bool{}

	panelAction := func(name string) *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
		return panel.NewHeaderAction(name).Callback(func(*ctxAction.Action) error { ran[name] = true; return nil })
	}
	menuAction := func(name string) *actions.MenuActionResolvable[*ctxPanel.PanelMenu, any] {
		return panel.NewMenuAction(name).Callback(func(*ctxPanel.PanelMenu) error { ran[name] = true; return nil })
	}
	pageAction := corePage.NewHeaderActionResolvable[any]("page-purge").Callback(func(*ctxPanel.PanelPage) error {
		ran["page-purge"] = true
		return nil
	})

	firstMenu := panel.NewUserMenu().Actions(menuAction("menu-impersonate"))
	reports := pagepanel.NewCustomPanelPage("Reports", "/reports").
		Content(templ.Raw("reports")).
		HeaderActions(pageAction).
		HeaderActions()

	var patterns []string
	base := http.NewServeMux()
	panel.NewPanel(base).Path("admin").
		ObserveRoutes(func(pattern string) { patterns = append(patterns, pattern) }).
		HeaderActions(panelAction("panel-purge")).
		HeaderActions(panelAction("panel-refresh")).
		UserMenu(firstMenu).
		UserMenu(panel.NewUserMenu().Actions(menuAction("menu-old")).Actions(menuAction("menu-profile"))).
		PanelItems(reports).
		RegisterRoutes()

	for _, replaced := range []string{"panel-purge", "menu-impersonate", "menu-old", "page-purge"} {
		for _, pattern := range patterns {
			if !strings.HasSuffix(pattern, "/"+replaced) {
				continue
			}
			target := pattern[strings.Index(pattern, "/"):]
			request := httptest.NewRequest(http.MethodPost, target, nil)
			request.Header.Set("HX-Request", "true")
			base.ServeHTTP(httptest.NewRecorder(), request)
			t.Errorf("replaced action %s still has a route (%s); callback ran: %v", replaced, pattern, ran[replaced])
		}
	}
	for _, kept := range []string{"panel-refresh", "menu-profile"} {
		found := false
		for _, pattern := range patterns {
			found = found || strings.HasSuffix(pattern, "/"+kept)
		}
		if !found {
			t.Errorf("current action %s has no route among %v", kept, patterns)
		}
	}
}
