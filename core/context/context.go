package context

import (
	"encoding/json"
	"net/http"
	"path"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

type Context struct {
	// Request is your *http.Request for the current request
	Request *http.Request
	//Writer is your http.ResponseWriter for the current request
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

// GetWriter returns the current response writer for the ongoing request
func (a *Context) GetWriter() http.ResponseWriter {
	return a.Writer
}

// TOOD - remove since this is duplicated by FromCtx in sessions
func (a *Context) User() (user.IUser, bool) {
	session, err := auth.Store.Get(a.GetRequest(), "iridium-session")
	if err != nil {
		return nil, false
	}
	var userId any
	if userId = session.Values["user_id"]; userId == nil {
		return nil, false
	}
	if user.UserFactory == nil {
		return nil, false
	}
	userType := user.UserFactory()
	id, ok := userId.(uint)
	if !ok {
		return nil, false
	}
	user, err := userType.GetById(id)
	if err != nil {
		return nil, false
	}
	return user, true
}

func (a *Context) UserPtr() user.IUser {
	user, _ := a.User()
	return user
}

// GetPanelPath attempts to get your current panel's path form your request context for you
// this should be set via middleware attached to your panel.
func (a *Context) GetPanelPath() string {
	panelPrefix := a.Request.Context().Value(ctxkeys.PanelPath)
	if panelPrefix == nil {
		return ""
	}
	return panelPrefix.(string)
}

// HXRedirect will perform an HTMX redirect to the given URL, swapping the content of the #content element
// with the response from the URL.
// HXRedirect prepends the current panel route to the provided URL. So a url of "/appointments" will become "/admin/appointments"
// if your panel is called "admin" for example.
// See HXRedirectRaw for full control
func (a *Context) HXRedirect(url string) {
	a.HXRedirectRaw(a.GetPanelPath() + url)
}

// HXRedirect will perform an HTMX redirect to the given URL, swapping the content of the #content element
// with the response from the URL.
func (a *Context) HXRedirectRaw(url string) {
	data := struct {
		Path   string `json:"path"`
		Target string `json:"target"`
		Swap   string `json:"swap"`
	}{
		Path:   url,
		Target: "#content",
		Swap:   "innerHTML",
	}
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		panic(err)
	}
	a.Writer.Header().Set("HX-Location", string(jsonData))
}

// Reload is a `soft` reload that tries to reload only the content inside of the #content div (like a form or table).
// It tries not to reload your sidebar, or any other content other than your main page content, if possible.
func (a *Context) Reload() {
	redirectRoute := a.Request.Header.Get("Hx-Current-Url")
	if redirectRoute == "" {
		redirectRoute = a.Request.URL.RequestURI()
	}

	if a.Request.Header.Get("HX-Request") == "true" {
		locationPayload := map[string]string{
			"path":   redirectRoute,
			"target": "#content",
			"swap":   "morph",
		}

		jsonPayload, err := json.Marshal(locationPayload)
		if err != nil {
			// Fallback if JSON fails
			a.Writer.Header().Set("HX-Location", redirectRoute)
		} else {
			a.Writer.Header().Set("HX-Location", string(jsonPayload))
		}
	} else {
		http.Redirect(a.Writer, a.Request, redirectRoute, http.StatusSeeOther)
	}
}

// HardReload issues a full page reload. This will reload all scripts, the current page, etc.
func (a *Context) HardReload() {
	if a.Request.Header.Get("HX-Request") == "true" {
		a.Writer.Header().Set("HX-Refresh", "true")
		a.Writer.WriteHeader(http.StatusOK)
	} else {
		// Normal request → standard redirect
		http.Redirect(a.Writer, a.Request, a.Request.URL.RequestURI(), http.StatusSeeOther)
	}
}

// HardRedirect will redirect the user via a full page reload to a specific path inside the current panel.
// For example, calling HardRedirect("/users") will attempt to redirect the user to "/admin/users" assuming
// your panel's base route is "/admin"
func (a *Context) HardRedirect(url string) {
	panelPath, ok := a.Request.Context().Value(ctxkeys.PanelPath).(string)
	if !ok {
		http.Error(a.Writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(a.Writer, a.Request, path.Join(panelPath, url), http.StatusSeeOther)
}

// HardReload issues a full page reload to a new url.
func (a *Context) HardReloadTo(url string) {
	if a.Request.Header.Get("HX-Request") == "true" {
		a.Writer.Header().Set("HX-Redirect", url)
		a.Writer.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(a.Writer, a.Request, url, http.StatusSeeOther)
}

// AppendHXTrigger appends a trigger to the HX-Trigger header.
func (a *Context) AppendHXTrigger(key string, value any) {
	header := a.Writer.Header()

	var triggers map[string]any

	if existing := header.Get("HX-Trigger"); existing != "" {
		_ = json.Unmarshal([]byte(existing), &triggers)
	}

	if triggers == nil {
		triggers = make(map[string]any)
	}

	triggers[key] = value

	data, err := json.Marshal(triggers)
	if err != nil {
		return
	}

	header.Set("HX-Trigger", string(data))
}

func (a *Context) GetSlugId() string {
	return "0"
}
