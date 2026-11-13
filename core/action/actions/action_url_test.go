package actions_test

import (
	"bytes"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/network/routes"
)

type urlActionCity struct{ ID uint }

func urlActionPage() *ctxPanel.PanelPage {
	request := httptest.NewRequest(http.MethodGet, "/cities", nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	return &ctxPanel.PanelPage{Context: ctxBase.NewContext(request, httptest.NewRecorder())}
}

func renderAction(t *testing.T, concrete actions.IActionConcrete) string {
	t.Helper()
	if concrete == nil {
		t.Fatal("the action did not resolve")
	}
	var out bytes.Buffer
	if err := concrete.Component().Render(stdcontext.Background(), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	return out.String()
}

func headerAction(name string) *actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, urlActionCity] {
	actions.RegisterPageHeaderAction[urlActionCity]()
	return actions.NewActionResolvable[*ctxPanel.PanelPage, urlActionCity](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}

// An action could only run a callback or open a form: Link() styles the
// button like a link, but it still posts to the action's route. URL makes an
// action a link to an address, worked out per request with URLFn, opened in
// a new tab with OpenInNewTab.
func TestAURLActionIsALink(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	anchor := regexp.MustCompile(`<a\b[^>]*>`)

	external := renderAction(t, headerAction("Map").URL("https://maps.example.com/?q=Edmonton").OpenInNewTab().Resolve(urlActionPage()))
	tag := anchor.FindString(external)
	for _, want := range []string{`href="https://maps.example.com/?q=Edmonton"`, `target="_blank"`, `rel="noopener noreferrer"`} {
		if !strings.Contains(tag, want) {
			t.Errorf("the map action's link lacks %s: %s", want, external)
		}
	}
	if strings.Contains(external, "hx-post") {
		t.Errorf("a link action posts to a route: %s", external)
	}

	inPanel := renderAction(t, headerAction("Cities").URLFn(func(ctx *ctxPanel.PanelPage) string {
		return ctx.PanelPath() + "/cities"
	}).Resolve(urlActionPage()))
	if tag := anchor.FindString(inPanel); !strings.Contains(tag, `href="/admin/cities"`) || strings.Contains(tag, "target=") {
		t.Errorf("the panel link renders %s", inPanel)
	}

	script := renderAction(t, headerAction("Script").URL("javascript:alert(1)").Resolve(urlActionPage()))
	if strings.Contains(script, "javascript:") {
		t.Errorf("a javascript: URL reached the page: %s", script)
	}

	disabled := renderAction(t, headerAction("Closed").URL("/admin/closed").Disabled().Resolve(urlActionPage()))
	if tag := anchor.FindString(disabled); strings.Contains(tag, "href=") || !strings.Contains(tag, `aria-disabled="true"`) {
		t.Errorf("a disabled link should have no address and say it is disabled: %s", disabled)
	}

	menu := actions.NewMenuActionResolvable[*ctxPanel.PanelMenu, urlActionCity]("Help").URL("/admin/help")
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	item := renderAction(t, menu.Resolve(&ctxPanel.PanelMenu{Context: ctxBase.NewContext(request, httptest.NewRecorder())}))
	if tag := anchor.FindString(item); !strings.Contains(tag, `href="/admin/help"`) || !strings.Contains(tag, "ir-menu-item") {
		t.Errorf("the menu item should be a link: %s", item)
	}
}
