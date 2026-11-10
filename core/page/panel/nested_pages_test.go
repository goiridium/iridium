package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/form"
	corePage "github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type campusBuilding struct {
	ID   string
	Name string
}

type campusRoom struct {
	ID   string
	Name string
}

type roomFixture struct {
	ID   string
	Name string
}

type recordingMux struct {
	patterns []string
}

func (m *recordingMux) HandleFunc(pattern string, _ func(http.ResponseWriter, *http.Request)) {
	m.patterns = append(m.patterns, pattern)
}

func (m *recordingMux) Handle(pattern string, _ http.Handler) {
	m.patterns = append(m.patterns, pattern)
}

func (m *recordingMux) WithMiddleware(_ ...func(http.Handler) http.Handler) wrapper.IMux {
	return m
}

func TestNestedPagesComposeThreeRequestScopedRecordRoutes(t *testing.T) {
	buildingPage := NewPanelFormRecordPage("Edit", "/{id}/edit", form.NewForm[campusBuilding](nil)).
		RecordParam("building").
		Route("/campuses/{campus}/buildings/{building}/edit")
	roomPage := NewPanelFormRecordPage("Edit", "/{id}/edit", form.NewForm[campusRoom](nil)).
		RecordParam("room")
	fixturePage := NewPanelFormRecordPage("Edit", "/{id}/edit", form.NewForm[roomFixture](nil)).
		RecordParam("fixture")

	buildingPage.NestedPages("rooms", roomPage)
	roomPage.NestedPages("fixtures", fixturePage)
	buildingPage.CompileRoute("")

	assertRoute(t, buildingPage.GetSlug(), "/campuses/{campus}/buildings/{building}/edit")
	assertRoute(t, roomPage.GetSlug(), "/campuses/{campus}/buildings/{building}/edit/rooms/{room}/edit")
	assertRoute(t, fixturePage.GetSlug(), "/campuses/{campus}/buildings/{building}/edit/rooms/{room}/edit/fixtures/{fixture}/edit")

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("campus", "2")
	request.SetPathValue("building", "8")
	request.SetPathValue("room", "5")
	url, err := fixturePage.URL(request, routes.Set("fixture", 11))
	if err != nil {
		t.Fatalf("resolve fixture URL: %v", err)
	}
	assertRoute(t, url, "/campuses/2/buildings/8/edit/rooms/5/edit/fixtures/11/edit")

	mux := &recordingMux{}
	buildingPage.RegisterRoutes(mux)
	// Each page: its own route, and its form's fill, refresh, live, action,
	// upload (GET and POST) and search routes.
	if got, want := len(mux.patterns), 24; got != want {
		t.Fatalf("registered %d routes, want %d for three page definitions", got, want)
	}
	for _, pattern := range mux.patterns {
		if pattern == "" {
			t.Fatal("registered an empty route pattern")
		}
	}
}

func TestNestedPagesDoNotJoinParentSubPageTabs(t *testing.T) {
	parent := NewCustomPanelPage("Overview", "/overview")
	settings := NewCustomPanelPage("Settings", "/settings")
	room := NewCustomPanelPage("Room", "/{room}")

	parent.SubPages(settings).NestedPages("rooms", room)
	parent.CompileRoute("")

	if tabs := parent.GetPageTabs(); len(tabs) != 2 || IPanel.ResolvePageTabConcrete(tabs[0], navTestCtx()).Name != "Overview" || tabs[1] != settings {
		t.Fatalf("parent tabs = %#v, want only the parent resource pages", tabs)
	}
	if tabs := settings.GetPageTabs(); len(tabs) != 2 {
		t.Fatalf("sub-page received %d tabs, want 2", len(tabs))
	}
	if tabs := room.GetPageTabs(); len(tabs) != 0 {
		t.Fatalf("nested page received %d parent tabs, want none", len(tabs))
	}
	assertRoute(t, settings.GetSlug(), "/overview/settings")
	assertRoute(t, room.GetSlug(), "/overview/rooms/{room}")
}

func TestNestedPageRoutesApplyEachPageMiddlewareOnce(t *testing.T) {
	parentCalls := 0
	childCalls := 0
	count := func(calls *int) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				*calls = *calls + 1
				next.ServeHTTP(w, r)
			})
		}
	}

	child := NewCustomPanelPage("Room", "/{room}").
		Middleware(count(&childCalls)).
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("/probe", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
		})
	parent := NewCustomPanelPage("Overview", "/overview").
		Middleware(count(&parentCalls)).
		NestedPages("rooms", child)
	parent.CompileRoute("")

	mux := http.NewServeMux()
	parent.RegisterRoutes(wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/overview/rooms/5/probe", nil))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if parentCalls != 1 || childCalls != 1 {
		t.Fatalf("middleware calls = parent %d, child %d; want one each", parentCalls, childCalls)
	}
}

func TestRecordPageDriverResolvesFromAncestorRouteScope(t *testing.T) {
	northRooms := []campusRoom{{ID: "5", Name: "North Sentinel"}}
	southRooms := []campusRoom{{ID: "5", Name: "South Sentinel"}}
	northDriver := slicedriver.NewSliceDriver(&northRooms, nil)
	southDriver := slicedriver.NewSliceDriver(&southRooms, nil)

	definition := form.NewForm[campusRoom](nil).DriverFn(func(ctx *ctxDriver.Resolve) (driver.IDriver[campusRoom], error) {
		campus, err := routes.IntParam(ctx.Request, "campus", 1, 2)
		if err != nil {
			return nil, err
		}
		if campus == 1 {
			return northDriver, nil
		}
		return southDriver, nil
	})
	page := NewPanelFormRecordPage("Edit", "/{id}/edit", definition).
		RecordParam("room").
		Route("/campuses/{campus}/rooms/{room}/edit")

	for _, test := range []struct {
		campus string
		want   string
	}{
		{campus: "1", want: "North Sentinel"},
		{campus: "2", want: "South Sentinel"},
	} {
		t.Run(test.campus, func(t *testing.T) {
			t.Parallel()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.SetPathValue("campus", test.campus)
			request.SetPathValue("room", "5")
			resolved, err := page.Driver.Resolve(ctxDriver.NewResolveContext(httptest.NewRecorder(), request))
			if err != nil {
				t.Fatalf("resolve driver: %v", err)
			}
			record, err := resolved.FindByID(request.Context(), request.PathValue("room"))
			if err != nil {
				t.Fatalf("find room: %v", err)
			}
			if record.Name != test.want {
				t.Fatalf("room = %q, want %q", record.Name, test.want)
			}
		})
	}

	invalid := httptest.NewRequest(http.MethodGet, "/", nil)
	invalid.SetPathValue("campus", "3")
	_, err := page.Driver.Resolve(ctxDriver.NewResolveContext(httptest.NewRecorder(), invalid))
	if err == nil {
		t.Fatal("expected an invalid campus scope to reject driver resolution")
	}
}

func TestRecordPageHeaderActionsUseNamedRecordParameterAndCompiledRoute(t *testing.T) {
	action := corePage.NewHeaderRecordActionResolvable[campusRoom]("next").
		Callback(func(*ctxPanel.PanelPageRecord[campusRoom]) error { return nil })
	page := NewPanelFormRecordPage("Edit", "/{id}/edit", form.NewForm[campusRoom](nil)).
		RecordParam("room").
		Route("/campuses/{campus}/rooms/{room}/edit").
		HeaderActions(action)
	page.CompileRoute("")

	if action.RecordParamStr != "room" {
		t.Fatalf("action record parameter = %q, want room", action.RecordParamStr)
	}
	mux := &recordingMux{}
	page.RegisterRoutes(mux)
	assertRegisteredRoute(t, mux.patterns, "POST /campuses/{campus}/rooms/{room}/edit/header-actions/next")
}

func assertRoute(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("route = %q, want %q", got, want)
	}
}

func assertRegisteredRoute(t *testing.T, patterns []string, want string) {
	t.Helper()
	for _, pattern := range patterns {
		if pattern == want {
			return
		}
	}
	t.Fatalf("route %q was not registered in %#v", want, patterns)
}
