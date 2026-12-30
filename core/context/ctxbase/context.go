package ctxbase

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/internal/routeparam"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
)

type Context struct {
	// Request is your *http.Request for the current request
	Request *http.Request
	// Writer is your http.ResponseWriter for the current request
	Writer http.ResponseWriter
}

func NewContext(request *http.Request, writer http.ResponseWriter) Context {
	return Context{
		Request: request,
		Writer:  writer,
	}
}

// GetRequest returns the current *http.Request object
func (a *Context) GetRequest() *http.Request {
	return a.Request
}

// Config returns the config of the app the request belongs to
// (config.From): a callback reads the app's settings through it.
func (a *Context) Config() *config.IridiumConfig {
	if a == nil || a.Request == nil {
		return config.From(nil)
	}
	return config.From(a.Request.Context())
}

// ConfigFor returns the config of the app ctx's request belongs to, as
// Context.Config does for any Iridium context: the defaults for a nil ctx or
// one without a request.
func ConfigFor(ctx CustomContext) *config.IridiumConfig {
	return config.From(RequestContext(ctx))
}

// RequestContext returns the context of ctx's request (the app's state, the
// request's cancellation), or context.Background() for a nil ctx or one
// without a request.
func RequestContext(ctx CustomContext) context.Context {
	if ctx == nil {
		return context.Background()
	}
	if value := reflect.ValueOf(ctx); value.Kind() == reflect.Pointer && value.IsNil() {
		return context.Background()
	}
	if r := ctx.GetRequest(); r != nil {
		return r.Context()
	}
	return context.Background()
}

// Param returns a named value captured by the active route.
func (a *Context) Param(name string) string {
	if a == nil || a.Request == nil {
		return ""
	}
	return a.Request.PathValue(name)
}

// IntParam returns a bounded integer captured by the active route. Missing,
// malformed, and out-of-range values return a 404-compatible parameter error.
func (a *Context) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, a.Param(name), minValue, maxValue)
}

// GetWriter returns the current response writer for the ongoing request
func (a *Context) GetWriter() http.ResponseWriter {
	return a.Writer
}

// User returns the request's signed-in user, if any: the one the auth
// middleware (RequireUserAccount) found, kept on the request context under
// ctxkeys.User, or else the app's guard's answer for the request (config
// Guard), which a panel asks for once per request. A guard that fails counts
// as no user here; RequireUserAccount answers such a request with 500.
func (a *Context) User() (user.IUser, bool) {
	if v := a.GetRequest().Context().Value(ctxkeys.User); v != nil {
		if u, ok := v.(user.IUser); ok {
			return u, true
		}
	}
	u, err := guard.Resolve(a.appGuard(), a.GetRequest())
	if err != nil || u == nil {
		return nil, false
	}
	return u, true
}

// UserAs returns the signed-in user as the app's own user type, which the
// type argument names: ctx.UserAs[*AppUser](). ok is false when nobody is
// signed in, or when the user is of another type.
func (a *Context) UserAs[T user.IUser]() (T, bool) {
	u, ok := a.User()
	if !ok {
		var zero T
		return zero, false
	}
	t, ok := u.(T)
	return t, ok
}

// PanelPath attempts to get your current panel's path form your request context for you
// this should be set via middleware attached to your panel.
func (a *Context) PanelPath() string {
	panelPrefix := a.Request.Context().Value(ctxkeys.PanelPath)
	if panelPrefix == nil {
		return ""
	}
	s, ok := panelPrefix.(string)
	if !ok {
		return ""
	}
	return s
}

// joinPanelPath joins the current panel prefix with a panel-relative target,
// guaranteeing exactly one slash between them and no trailing slash. This lets
// callers write ctx.HardRedirect("settings") (or "/settings") and reliably get
// "/admin/settings" rather than "/adminsettings". A trailing slash on the
// target is also stripped so the result doesn't land on an unexpected route.
//
// Query strings / fragments on the relative target are preserved; only path
// slashes at the join and the very end are normalized.
func joinPanelPath(panelPath, relative string) string {
	combined := strings.TrimRight(panelPath, "/") + "/" + strings.TrimLeft(relative, "/")
	// Trim a trailing slash, but only on the path portion (leave query/fragment alone).
	if i := strings.IndexAny(combined, "?#"); i != -1 {
		path, rest := combined[:i], combined[i:]
		path = strings.TrimRight(path, "/")
		if path == "" {
			path = "/"
		}
		return path + rest
	}
	combined = strings.TrimRight(combined, "/")
	if combined == "" {
		return "/"
	}
	return combined
}

// Redirect performs an HTMX-boosted navigation to a panel-relative URL,
// swapping only the #content element.
func (a *Context) Redirect(url string) {
	a.RedirectRaw(joinPanelPath(a.PanelPath(), url))
}

// RedirectRaw performs an HTMX-boosted navigation to an absolute URL,
// swapping only the #content element. From a standalone page, which has no
// panel chrome to keep, it loads the URL as a full page (HardRedirectRaw).
func (a *Context) RedirectRaw(url string) {
	if standalone, _ := a.Request.Context().Value(ctxkeys.StandalonePage).(bool); standalone {
		a.HardRedirectRaw(url)
		return
	}
	payload, err := json.Marshal(map[string]string{
		"path":   url,
		"target": "#content",
		"swap":   "innerHTML",
	})
	if err != nil {
		report.Errorf(a.Request, "redirect to %q failed: %w", url, err)
		i18n.Error(a.Request.Context(), a.Writer, "errors.internal", http.StatusInternalServerError)
		return
	}
	a.Writer.Header().Set("HX-Location", string(payload))
}

// pageURL is the page the request came from: HX-Current-Url, else this
// site's Referer (a plain form post sends one), else the request's own URL
// with the panel prefix put back. From an action, the request's URL is the
// action's POST route, which answers a GET with 405.
func (a *Context) pageURL() string {
	if current := a.Request.Header.Get("HX-Current-Url"); current != "" {
		return current
	}
	if referer, err := url.Parse(a.Request.Header.Get("Referer")); err == nil && referer.Host != "" && referer.Host == a.Request.Host {
		return referer.RequestURI()
	}
	// Inside a panel the request's path has the panel prefix stripped.
	return joinPanelPath(a.PanelPath(), a.Request.URL.RequestURI())
}

// Reload performs a soft reload of the #content element only, preserving the
// sidebar and other layout chrome. Falls back to a full redirect for non-HTMX requests.
// It reloads the page the request came from (see pageURL).
func (a *Context) Reload() {
	currentURL := a.pageURL()

	if a.Request.Header.Get("HX-Request") != "true" {
		http.Redirect(a.Writer, a.Request, currentURL, http.StatusSeeOther)
		return
	}

	payload, err := json.Marshal(map[string]string{
		"path":   currentURL,
		"target": "#content",
		"swap":   "innerMorph",
	})
	if err != nil {
		// Plain string fallback is valid for HX-Location
		a.Writer.Header().Set("HX-Location", currentURL)
		return
	}
	a.Writer.Header().Set("HX-Location", string(payload))
}

// widgetRefresh starts the name of the client event that asks a widget of the
// page to render again. The widget's slug follows.
const widgetRefresh = "iridium-refresh-widget:"

// RefreshWidget renders one of the page's header or footer widgets again, by
// the name it was given (tablewidget.New("people", ...)), through the
// widget's own routes and their checks. Reload renders the whole page and
// starts every form on it afresh: a date, a choice or a repeater row that
// isn't saved yet is gone. This leaves the rest of the page as it is. Call it
// once for each widget to refresh.
//
// A table keeps its page, sort, search and selection. A form starts afresh. A
// widget that is hidden from the user now leaves the page, but one that was
// hidden when the page loaded isn't there to refresh: Reload shows it.
//
// It's for the callbacks of the page: those of its actions, its form or table
// and its widgets. A name none of its widgets has fails the request in
// development, and is logged elsewhere. After a save, a form whose hook calls
// it leaves the page in place, as with DisableReloadAfterSubmit.
func (a *Context) RefreshWidget(name string) {
	widgets, _ := a.Request.Context().Value(ctxkeys.PageWidgets).(map[string]string)
	slug, ok := widgets[strings.Trim(name, "/")]
	if !ok {
		names := "none"
		if len(widgets) > 0 {
			names = strings.Join(slices.Sorted(maps.Keys(widgets)), ", ")
		}
		logger.Assert("RefreshWidget(%q): the page this request belongs to has no header or footer widget of that name. Its widgets: %s.", name, names)
		return
	}
	a.Trigger(widgetRefresh+slug, nil)
}

// RefreshesWidget reports whether the response with the header h refreshes a
// widget (RefreshWidget).
func RefreshesWidget(h http.Header) bool {
	for name := range triggersIn(h) {
		if strings.HasPrefix(name, widgetRefresh) {
			return true
		}
	}
	return false
}

// HardReload triggers a full page reload of the page the request came from,
// re-fetching all scripts and layout: from an action, the page it was clicked
// on (HX-Current-Url), not the action's own URL. Works for both HTMX and
// standard requests.
func (a *Context) HardReload() {
	a.HardRedirectRaw(a.pageURL())
}

// HardRedirect triggers a full page navigation to a panel-relative URL.
// Unlike Redirect, this reloads the entire page including scripts and layout.
func (a *Context) HardRedirect(url string) {
	a.HardRedirectRaw(joinPanelPath(a.PanelPath(), url))
}

// HardRedirectRaw triggers a full page navigation to an absolute URL.
// Unlike RedirectRaw, this reloads the entire page including scripts and layout.
func (a *Context) HardRedirectRaw(url string) {
	if a.Request.Header.Get("HX-Request") == "true" {
		a.Writer.Header().Set("HX-Redirect", url)
		a.Writer.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(a.Writer, a.Request, url, http.StatusSeeOther)
}

// RefreshNavigation asks the current client to re-render its sidebar.
// Use an SSE broadcast when navigation must refresh independently of a request.
func (a *Context) RefreshNavigation() {
	a.Trigger("iridium-nav-refresh", nil)
}

// Trigger sends the browser the client event key, with value as its detail,
// through the response's HX-Trigger header. Several calls send several events.
func (a *Context) Trigger(key string, value any) {
	AddTrigger(a.Writer.Header(), key, value)
}

// AddTrigger adds the client event key, with value as its detail, to the
// HX-Trigger header in h, keeping the events already there. Middleware that
// has no Context uses it; htmx reads the header on its own requests only.
func AddTrigger(h http.Header, key string, value any) {
	if value == nil {
		value = map[string]any{}
	}
	triggers := triggersIn(h)
	triggers[key] = value
	setTriggers(h, triggers)
}

// MergeTriggers adds the client events in the HX-Trigger header of from to
// those in h's.
func MergeTriggers(h, from http.Header) {
	triggers := triggersIn(h)
	maps.Copy(triggers, triggersIn(from))
	setTriggers(h, triggers)
}

// triggersIn returns the client events in h's HX-Trigger header with their
// details.
func triggersIn(h http.Header) map[string]any {
	var triggers map[string]any

	if existing := h.Get("HX-Trigger"); existing != "" {
		if err := json.Unmarshal([]byte(existing), &triggers); err != nil {
			// A header set directly holds bare, comma-separated event names;
			// keep them as events without detail.
			triggers = make(map[string]any)
			for _, name := range strings.Split(existing, ",") {
				if name = strings.TrimSpace(name); name != "" {
					triggers[name] = map[string]any{}
				}
			}
		}
	}

	if triggers == nil {
		triggers = make(map[string]any)
	}
	return triggers
}

func setTriggers(h http.Header, triggers map[string]any) {
	data, err := json.Marshal(triggers)
	if err != nil {
		return
	}

	h.Set("HX-Trigger", string(data))
}
