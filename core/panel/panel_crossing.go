package panel

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// mountedPanelPaths records every mounted panel prefix so a request can tell
// which panel the browser is currently showing.
var mountedPanelPaths = struct {
	sync.RWMutex
	paths map[string]struct{}
}{paths: map[string]struct{}{}}

func registerMountedPanelPath(path string) {
	mountedPanelPaths.Lock()
	defer mountedPanelPaths.Unlock()
	mountedPanelPaths.paths[normalisePanelPrefix(path)] = struct{}{}
}

func normalisePanelPrefix(path string) string {
	return strings.TrimRight(path, "/")
}

// owningPanelPath returns the mounted panel prefix that serves urlPath, using
// the longest matching prefix so nested panels win over the root panel.
func owningPanelPath(urlPath string) (string, bool) {
	mountedPanelPaths.RLock()
	defer mountedPanelPaths.RUnlock()

	owner, found := "", false
	for prefix := range mountedPanelPaths.paths {
		if prefix != "" && urlPath != prefix && !strings.HasPrefix(urlPath, prefix+"/") {
			continue
		}
		if !found || len(prefix) > len(owner) {
			owner, found = prefix, true
		}
	}
	return owner, found
}

// redirectCrossPanelNavigation turns an HTMX #content navigation into a full
// page load when it leaves the panel the browser is showing. Swapping only
// #content would keep the previous panel's sidebar, header and theme. This
// covers sidebar links and HX-Location redirects alike.
func redirectCrossPanelNavigation(w http.ResponseWriter, r *http.Request, panelPath string) bool {
	if r.Method != http.MethodGet || r.Header.Get("HX-Request") != "true" {
		return false
	}
	if !strings.HasSuffix(r.Header.Get("HX-Target"), "#content") {
		return false
	}
	current, err := url.Parse(r.Header.Get("HX-Current-URL"))
	if err != nil || current.Path == "" {
		return false
	}
	currentPanel, ok := owningPanelPath(current.Path)
	if !ok || currentPanel == normalisePanelPrefix(panelPath) {
		return false
	}

	w.Header().Set("HX-Redirect", r.URL.RequestURI())
	w.WriteHeader(http.StatusOK)
	return true
}
