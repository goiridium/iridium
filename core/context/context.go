package context

import (
	"encoding/hex"
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/auth"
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
func (a *Context) User() (auth.IUser, bool) {
	session, err := auth.Store.Get(a.GetRequest(), "iridium-session")
	if err != nil {
		return nil, false
	}
	var userId any
	if userId = session.Values["user_id"]; userId == nil {
		return nil, false
	}
	if auth.UserFactory == nil {
		return nil, false
	}
	userType := auth.UserFactory()
	user, err := userType.GetById(userId.(uint))
	if err != nil {
		return nil, false
	}
	return user, true
}

func (a *Context) UserPtr() auth.IUser {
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

// Reload is a `soft` reload that tries to reload only the content inside of the #content div (like a form or table).
// It tries not to reload your sidebar, or any other content other than your main page content, if possible.
func (a *Context) Reload() {
	redirectRoute := a.Request.Header.Get("Hx-Current-Url")
	if redirectRoute == "" {
		redirectRoute = a.Request.URL.RequestURI()
	}

	if a.Request.Header.Get("HX-Request") == "true" {
		// Create the HX-Location payload
		// This tells HTMX: "Fetch this path, put it in #content, and use a morph swap"
		locationPayload := map[string]string{
			"path":   redirectRoute,
			"target": "#content", // The ID you want to refresh
			"swap":   "morph",    // Since you are using the morph extension
		}

		jsonPayload, err := json.Marshal(locationPayload)
		if err != nil {
			// Fallback if JSON fails
			a.Writer.Header().Set("HX-Location", redirectRoute)
		} else {
			a.Writer.Header().Set("HX-Location", string(jsonPayload))
		}

		// Crucial: You can now set OTHER headers here, and they will run!
		// a.Writer.Header().Set("HX-Trigger", `{"showMessage": "Saved Successfully"}`)

		a.Writer.WriteHeader(http.StatusOK)
	} else {
		// Normal request → standard redirect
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

// TODO - handle multiple values in HX-Trigger. The notification overwrites the clear trigger
func (a *Context) LogoutUser() {
	//errorNotification := func() {
	//	notification.NewNotification("Could not logout").
	//		Description("We could not log you out, please try again later.").
	//		Type(notification.Danger).
	//		Send(a.Writer)
	//}

	session, err := auth.Store.Get(a.Request, "iridium-session")
	if err != nil {
		//errorNotification()
		return
	}

	// Remove user data
	session.Values = make(map[interface{}]interface{})

	// Clear HTMX History cache + other vals
	a.AppendHXTrigger("HX-Trigger", "ClearHTMXSession")

	// Save the session back to the client
	err = session.Save(a.Request, a.Writer)
	if err != nil {
		//errorNotification()
		return
	}
	// Force a reload
	a.HardReload()
	//notification.NewNotification("Logging you out!").Send(a.Writer)
}

func (a *Context) GetSlugId() string {
	return "0"
}

// GetOrSetSessionID returns the anonymous session ID (UUID/Random String).
// If one does not exist, it creates it and sets the cookie on the response.
func (a *Context) GetOrSetSessionID() string {
	const cookieName = "iridium-anon-id"

	// 1. Try to get existing cookie
	if cookie, err := a.Request.Cookie(cookieName); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	// 2. Generate new random ID (Simple Hex implementation to avoid external UUID deps)
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback in catastrophic failure
		return "anon-fallback-" + time.Now().String()
	}
	newID := hex.EncodeToString(bytes)

	// 3. Set Cookie
	http.SetCookie(a.Writer, &http.Cookie{
		Name:     cookieName,
		Value:    newID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Ensure you are using HTTPS or set to false for local dev
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().Add(24 * time.Hour * 30), // 30 Days
	})

	return newID
}
