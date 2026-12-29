package page_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/network/wrapper"
)

// --- mock mux ---

type registeredRoute struct {
	pattern string
	handler http.Handler
}

// recordingMux is the root recorder. All routes ultimately land here.
type recordingMux struct {
	routes []registeredRoute
}

func (m *recordingMux) HandleFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	m.Handle(pattern, http.HandlerFunc(fn))
}

func (m *recordingMux) Handle(pattern string, handler http.Handler) {
	m.routes = append(m.routes, registeredRoute{pattern: pattern, handler: handler})
}

func (m *recordingMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) wrapper.IMux {
	return &delegatingMux{parent: m, middleware: middleware}
}

// delegatingMux applies middleware and forwards all registrations to its parent.
type delegatingMux struct {
	parent     wrapper.IMux
	middleware []func(http.Handler) http.Handler
}

func (d *delegatingMux) HandleFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	d.Handle(pattern, http.HandlerFunc(fn))
}

func (d *delegatingMux) Handle(pattern string, handler http.Handler) {
	// Wrap handler with middleware (first entry wraps last, so first runs first).
	for i := len(d.middleware) - 1; i >= 0; i-- {
		handler = d.middleware[i](handler)
	}
	d.parent.Handle(pattern, handler)
}

func (d *delegatingMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) wrapper.IMux {
	combined := make([]func(http.Handler) http.Handler, len(d.middleware)+len(middleware))
	copy(combined, d.middleware)
	copy(combined[len(d.middleware):], middleware)
	return &delegatingMux{parent: d.parent, middleware: combined}
}

// --- helpers ---

func newMux() *recordingMux { return &recordingMux{} }

func findRoute(routes []registeredRoute, pattern string) *registeredRoute {
	for i := range routes {
		if routes[i].pattern == pattern {
			return &routes[i]
		}
	}
	return nil
}

// makeMiddleware returns middleware that sets a response header when invoked.
func makeMiddleware(headerKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(headerKey, "1")
			next.ServeHTTP(w, r)
		})
	}
}

func hasHeader(handler http.Handler, key string) bool {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(w, r)
	return w.Header().Get(key) != ""
}

func nopGetComponent(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
	return templ.NopComponent, nil
}

type recordingLogger struct {
	infos  []string
	errors []string
}

func (l *recordingLogger) Debug(string, ...any) {}
func (l *recordingLogger) Info(msg string, args ...any) {
	l.infos = append(l.infos, fmt.Sprintf(msg, args...))
}
func (l *recordingLogger) Warn(string, ...any) {}
func (l *recordingLogger) Error(msg string, args ...any) {
	l.errors = append(l.errors, fmt.Sprintf(msg, args...))
}

// --- tests ---

func TestRegisterRoutes_BasePathRegistered(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	mux := newMux()
	bp.RegisterRoutes(mux, nopGetComponent)

	if findRoute(mux.routes, "/home") == nil {
		t.Fatalf("expected route /home to be registered, got: %v", mux.routes)
	}
}

// Every page logged "Registering page" at info, the level apps run at, so an
// app's start printed a line per page that nobody could act on.
func TestRegisterRoutes_LogsNothingAtInfo(t *testing.T) {
	originalLogger := logger.Log
	recorded := &recordingLogger{}
	logger.SetLogger(recorded)
	t.Cleanup(func() { logger.SetLogger(originalLogger) })
	previousLevel, previousEnabled := logger.GetLevel(), logger.Enabled()
	logger.SetLevel(config.LogLevelInfo)
	logger.SetEnabled(true)
	t.Cleanup(func() { logger.SetLevel(previousLevel); logger.SetEnabled(previousEnabled) })

	bp := page.NewBasePage("Home", "home")
	bp.RegisterRoutes(newMux(), nopGetComponent)

	if len(recorded.infos) != 0 {
		t.Fatalf("registering a page logged at info: %v", recorded.infos)
	}
}

func TestRegisterRoutes_LogsComponentResolutionErrors(t *testing.T) {
	originalLogger := logger.Log
	recorded := &recordingLogger{}
	logger.SetLogger(recorded)
	t.Cleanup(func() { logger.SetLogger(originalLogger) })
	previousLevel := logger.GetLevel()
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })

	bp := page.NewBasePage("Schedule", "schedule")
	mux := newMux()
	bp.RegisterRoutes(mux, func(http.ResponseWriter, *http.Request) (templ.Component, error) {
		return nil, errors.New("parse start time: invalid time format")
	})

	route := findRoute(mux.routes, "/schedule")
	if route == nil {
		t.Fatal("expected /schedule route")
	}
	route.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/schedule", nil))

	if len(recorded.errors) != 1 || !strings.Contains(recorded.errors[0], "parse start time: invalid time format") {
		t.Fatalf("expected the resolution error to be logged, got %v", recorded.errors)
	}
}

func TestRegisterRoutes_AuthMiddlewareAppliedToBasePath(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	bp.AuthMiddleware(makeMiddleware("X-Auth"))

	mux := newMux()
	bp.RegisterRoutes(mux, nopGetComponent)

	route := findRoute(mux.routes, "/home")
	if route == nil {
		t.Fatal("expected /home route")
	}
	if !hasHeader(route.handler, "X-Auth") {
		t.Error("expected auth middleware to be applied to base path")
	}
}

func TestRegisterRoutes_MiddlewareAppliedToBasePath(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	bp.MiddlewareArr = []func(http.Handler) http.Handler{makeMiddleware("X-Custom")}

	mux := newMux()
	bp.RegisterRoutes(mux, nopGetComponent)

	route := findRoute(mux.routes, "/home")
	if route == nil {
		t.Fatal("expected /home route")
	}
	if !hasHeader(route.handler, "X-Custom") {
		t.Error("expected custom middleware to be applied to base path")
	}
}

func TestRegisterRoutes_CustomOuterThenAuthMiddleware(t *testing.T) {
	// RegisterRoutes applies auth first, then custom, so custom is the outermost
	// wrapper and therefore executes first on each request.
	order := []string{}

	authMw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			order = append(order, "auth")
			next.ServeHTTP(w, r)
		})
	}
	customMw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			order = append(order, "custom")
			next.ServeHTTP(w, r)
		})
	}

	bp := page.NewBasePage("Home", "home")
	bp.AuthMiddleware(authMw)
	bp.MiddlewareArr = []func(http.Handler) http.Handler{customMw}

	mux := newMux()
	bp.RegisterRoutes(mux, nopGetComponent)

	route := findRoute(mux.routes, "/home")
	if route == nil {
		t.Fatal("expected /home route")
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/home", nil)
	route.handler.ServeHTTP(w, r)

	// custom wraps auth (applied last = outermost), so custom runs first.
	if !slices.Equal(order, []string{"custom", "auth"}) {
		t.Errorf("expected middleware order [custom auth], got %v", order)
	}
}

func TestRegisterRoutes_NoCustomRoutesFn(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	mux := newMux()
	bp.RegisterRoutes(mux, nopGetComponent)

	if len(mux.routes) != 1 {
		t.Errorf("expected 1 registered route, got %d: %v", len(mux.routes), mux.routes)
	}
}

func TestRegisterRoutes_CustomRoutesFnRegistersWithSlugPrefix(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	bp.CustomRoutesFn = func(mux wrapper.IMux) {
		mux.HandleFunc("/settings", func(w http.ResponseWriter, r *http.Request) {})
	}

	root := newMux()
	bp.RegisterRoutes(root, nopGetComponent)

	if findRoute(root.routes, "/home/settings") == nil {
		patterns := make([]string, len(root.routes))
		for i, rt := range root.routes {
			patterns[i] = rt.pattern
		}
		t.Fatalf("expected /home/settings to be registered, got: %v", patterns)
	}
}

func TestRegisterRoutes_CustomRoutesHaveAuthMiddleware(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	bp.AuthMiddleware(makeMiddleware("X-Auth"))
	bp.CustomRoutesFn = func(mux wrapper.IMux) {
		mux.HandleFunc("/settings", func(w http.ResponseWriter, r *http.Request) {})
	}

	root := newMux()
	bp.RegisterRoutes(root, nopGetComponent)

	route := findRoute(root.routes, "/home/settings")
	if route == nil {
		t.Fatal("expected /home/settings route")
	}
	if !hasHeader(route.handler, "X-Auth") {
		t.Error("expected auth middleware to be applied to custom routes")
	}
}

func TestRegisterRoutes_CustomRoutesHaveMiddleware(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	bp.MiddlewareArr = []func(http.Handler) http.Handler{makeMiddleware("X-Custom")}
	bp.CustomRoutesFn = func(mux wrapper.IMux) {
		mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {})
	}

	root := newMux()
	bp.RegisterRoutes(root, nopGetComponent)

	route := findRoute(root.routes, "/home/profile")
	if route == nil {
		t.Fatal("expected /home/profile route")
	}
	if !hasHeader(route.handler, "X-Custom") {
		t.Error("expected custom middleware to be applied to custom routes")
	}
}

// ctx.RefreshWidget looks a widget up among those of the request's own page,
// also when the page is beneath one that has widgets.
func TestGetPageMux_KnowsTheWidgetsOfItsPage(t *testing.T) {
	orders := page.NewBasePage("Orders", "orders")
	order := page.NewBasePage("Order", "order")
	root := newMux()
	ordersMux := orders.GetPageMux(root)
	// The widgets are registered beneath the page, so after its mux is made.
	orders.WidgetSlugs = map[string]string{"totals": "/orders/totals"}

	widgets := map[string]map[string]string{}
	handler := func(w http.ResponseWriter, r *http.Request) {
		widgets[r.URL.Path], _ = r.Context().Value(ctxkeys.PageWidgets).(map[string]string)
	}
	ordersMux.HandleFunc("/orders/a", handler)
	order.GetPageMux(ordersMux).HandleFunc("/order/a", handler)
	for _, path := range []string{"/orders/a", "/order/a"} {
		findRoute(root.routes, path).handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	if widgets["/orders/a"]["totals"] != "/orders/totals" || len(widgets["/order/a"]) != 0 {
		t.Errorf("the pages' requests know the widgets %v", widgets)
	}
}

func TestGetPageMux_WithMiddlewareReturnsWrappedMux(t *testing.T) {
	bp := page.NewBasePage("Home", "home")
	bp.AuthMiddleware(makeMiddleware("X-Auth"))

	mux := newMux()
	result := bp.GetPageMux(mux)
	if result == wrapper.IMux(mux) {
		t.Error("expected a wrapped mux when middleware is configured")
	}
}

// Custom routes prefixed the page slug onto the whole pattern, so a
// method-qualified pattern ("POST /sync") became "/reportsPOST /sync" and
// net/http refused it at boot.
func TestCustomRoutesAcceptMethodPatterns(t *testing.T) {
	bp := page.NewBasePage("Reports", "reports")
	bp.CustomRoutesFn = func(mux wrapper.IMux) {
		mux.HandleFunc("GET /export", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		mux.Handle("POST /sync", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}))
	}

	serveMux := http.NewServeMux()
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("registering method-qualified custom routes panicked: %v", r)
			}
		}()
		bp.RegisterRoutes(wrapper.NewGeneralMux(serveMux), nopGetComponent)
	}()

	for _, test := range []struct {
		method, target string
		want           int
	}{
		{http.MethodGet, "/reports/export", http.StatusOK},
		{http.MethodPost, "/reports/sync", http.StatusAccepted},
		{http.MethodGet, "/reports/sync", http.StatusMethodNotAllowed},
	} {
		response := httptest.NewRecorder()
		serveMux.ServeHTTP(response, httptest.NewRequest(test.method, test.target, nil))
		if response.Code != test.want {
			t.Errorf("%s %s: status = %d, want %d", test.method, test.target, response.Code, test.want)
		}
	}
}
