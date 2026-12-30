package pages_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/network/wrapper"
)

var widgetPlace = regexp.MustCompile(`data-widget="([^"]*)" data-widget-url="([^"]*)"`)

// A callback that changed what one widget shows had only Reload to show it,
// which renders the whole page again, with every form on it afresh.
// RefreshWidget names the widget to the browser, which asks the widget's own
// route for it alone.
func TestACallbackRefreshesOneWidgetOfItsPage(t *testing.T) {
	defaults.RegisterDefaultViews()
	booked, closed := "41 beds", false
	desk := pages.NewCustomPanelPage("Desk", "/desks/{id}").
		HeaderActions(
			page.NewHeaderAction[any]("book").Callback(func(ctx *ctxpanel.PanelPage) error {
				booked = "42 beds"
				ctx.RefreshWidget("beds")
				return nil
			}),
			page.NewHeaderAction[any]("misspelt").Callback(func(ctx *ctxpanel.PanelPage) error {
				ctx.RefreshWidget("bed")
				return nil
			}),
		).
		HeaderWidgets(stats.New("beds").
			HiddenFn(func(*ctxwidget.Widget) (bool, error) { return closed, nil }).
			Stats(stats.NewStat("").Title("Booked").DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
				return booked + " at desk " + ctx.Param("id"), nil
			}))).
		FooterWidgets(visits("visits")).
		SubPages(pages.NewCustomPanelPage("Notes", "/notes").
			HeaderActions(page.NewHeaderAction[any]("beneath").Callback(func(ctx *ctxpanel.PanelPage) error {
				ctx.RefreshWidget("beds")
				return nil
			})))
	desk.CompileRoute("")
	mux := http.NewServeMux()
	desk.RegisterRoutes(wrapper.NewGeneralMux(mux))
	serve := func(method, target string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, target, nil)
		request.Header.Set("HX-Request", "true")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	places := widgetPlace.FindAllStringSubmatch(serve(http.MethodGet, "/desks/7").Body.String(), -1)
	if len(places) != 2 || places[0][1] == places[1][1] {
		t.Fatalf("the page holds the places %q, want one for each of its two widgets", places)
	}
	beds := places[0]

	answer := serve(http.MethodPost, "/desks/7/header-actions/book")
	if want := `{"iridium-refresh-widget:` + beds[1] + `":{}}`; answer.Header().Get("HX-Trigger") != want {
		t.Errorf("the action answered %d with HX-Trigger %s, want %s", answer.Code, answer.Header().Get("HX-Trigger"), want)
	}
	refreshed := serve(http.MethodGet, beds[2])
	place := widgetPlace.FindStringSubmatch(refreshed.Body.String())
	if refreshed.Code != http.StatusOK || place == nil || place[1] != beds[1] || place[2] != beds[2] {
		t.Fatalf("GET %s answered %d with the place %q, want the widget in its place", beds[2], refreshed.Code, place)
	}
	if body := refreshed.Body.String(); !strings.Contains(body, "42 beds at desk 7") || strings.Contains(body, "Visits") {
		t.Errorf("GET %s answered %s, want the widget alone, as it is now", beds[2], body)
	}

	// The checks of the widget's other routes: it is hidden from this user now.
	closed = true
	if refused := serve(http.MethodGet, beds[2]); refused.Code != http.StatusForbidden || strings.Contains(refused.Body.String(), "beds") {
		t.Errorf("a hidden widget's place answered %d: %s", refused.Code, refused.Body)
	}

	// A name the page's widgets don't have: loud in development, where a page
	// beneath another has none of its widgets either.
	asserts := logger.Asserts()
	t.Cleanup(func() { logger.SetAsserts(asserts) })
	for action, names := range map[string]string{"/desks/7/header-actions/misspelt": "beds, visits", "/desks/7/notes/header-actions/beneath": "none"} {
		logger.SetAsserts(false)
		if silent := serve(http.MethodPost, action).Header().Get("HX-Trigger"); silent != "" {
			t.Errorf("%s sent %s, want no event", action, silent)
		}
		logger.SetAsserts(true)
		func() {
			defer func() {
				if failed, _ := recover().(string); !strings.Contains(failed, "Its widgets: "+names) {
					t.Errorf("%s failed with %q, want the page's widgets %q named", action, failed, names)
				}
			}()
			serve(http.MethodPost, action)
		}()
	}
}

// pollingWidget is a widget type of an app's own, which renders itself again
// from a route beneath its slug.
type pollingWidget struct {
	*stats.StatsWidgetResolvable
}

func (p *pollingWidget) RegisterRoutes(mux wrapper.IMux) {
	mux.HandleFunc("GET "+p.GetSlug()+"/widget", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "its own answer")
	})
}

// The route a page adds to its widgets for RefreshWidget was at <slug>/widget,
// so a widget of an app's own with a route there stopped the app as it started.
func TestAWidgetKeepsItsOwnRouteBesideThePages(t *testing.T) {
	defaults.RegisterDefaultViews()
	desk := pages.NewCustomPanelPage("Desk", "/desk").HeaderWidgets(&pollingWidget{visits("visits")})
	desk.CompileRoute("")
	mux := http.NewServeMux()
	desk.RegisterRoutes(wrapper.NewGeneralMux(mux))
	get := func(target string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		return response
	}

	if own := get("/desk/visits/widget"); own.Body.String() != "its own answer" {
		t.Errorf("the widget's own route answered %d: %s", own.Code, own.Body)
	}
	place := widgetPlace.FindStringSubmatch(get("/desk").Body.String())
	if place == nil {
		t.Fatal("the page has no place for its widget")
	}
	if again := get(place[2]); again.Code != http.StatusOK || !widgetPlace.MatchString(again.Body.String()) {
		t.Errorf("GET %s answered %d: %s, want the widget in its place", place[2], again.Code, again.Body)
	}
}
