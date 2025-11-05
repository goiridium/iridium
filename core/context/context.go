package context

import (
	"encoding/json"
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

type DefaultUser = auth.User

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

func (a *Context) User() (*DefaultUser, bool) {
	user := a.Request.Context().Value("user")
	if user == nil {
		return nil, false
	}
	typedUser, ok := user.(*DefaultUser)
	if !ok {
		return nil, false
	}
	return typedUser, true
}

func (a *Context) UnwrapUser() *DefaultUser {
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
// HXRedirect prepends the current panel context. See HXRedirectRaw for full control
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

func (a *Context) ReloadCurrentPage() {
	redirectRoute := a.Request.Header.Get("Hx-Current-Url")
	if redirectRoute == "" {
		redirectRoute = a.Request.URL.RequestURI()
	}

	if a.Request.Header.Get("HX-Request") == "true" {
		// HTMX request → tell HTMX to redirect
		a.Writer.Header().Set("HX-Redirect", redirectRoute)
		a.Writer.WriteHeader(http.StatusOK)
	} else {
		// Normal request → standard redirect
		http.Redirect(a.Writer, a.Request, redirectRoute, http.StatusSeeOther)
	}
}
