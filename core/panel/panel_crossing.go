package panel

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

type panelsKey struct{}

// NewPanelsContext returns ctx carrying panels, those of the app ctx belongs
// to: a navigation from one of them to another loads the whole page. An app's
// requests carry its panels; a panel served without an app knows only itself.
func NewPanelsContext(ctx context.Context, panels []*Panel) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, panelsKey{}, panels)
}

func normalisePanelPrefix(path string) string {
	return strings.TrimRight(path, "/")
}

// owningPanelPath returns the path of the panel, a or one of its app's
// panels, that serves urlPath, using the longest matching prefix so nested
// panels win.
func owningPanelPath(urlPath string, a *Panel, panels []*Panel) (string, bool) {
	owner, found := "", false
	consider := func(p *Panel) {
		prefix := normalisePanelPrefix(p.path)
		if prefix != "" && urlPath != prefix && !strings.HasPrefix(urlPath, prefix+"/") {
			return
		}
		if !found || len(prefix) > len(owner) {
			owner, found = prefix, true
		}
	}
	consider(a)
	for _, p := range panels {
		consider(p)
	}
	return owner, found
}

// redirectCrossPanelNavigation turns an HTMX #content navigation into a full
// page load when it leaves the panel the browser is showing for a, another of
// the app's panels. Swapping only #content would keep the previous panel's
// sidebar, header and theme. This covers sidebar links and HX-Location
// redirects alike.
func redirectCrossPanelNavigation(w http.ResponseWriter, r *http.Request, a *Panel) bool {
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
	panels, _ := r.Context().Value(panelsKey{}).([]*Panel)
	currentPanel, ok := owningPanelPath(current.Path, a, panels)
	if !ok || currentPanel == normalisePanelPrefix(a.path) {
		return false
	}

	w.Header().Set("HX-Redirect", r.URL.RequestURI())
	w.WriteHeader(http.StatusOK)
	return true
}
