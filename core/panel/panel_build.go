package panel

import (
	"net/http"
	"strings"

	"github.com/goiridium/iridium/core/asset"
)

// loadNewBuild answers an HTMX #content navigation from a page opened before
// a deploy with a full page load: swapping only #content would leave the new
// build's page to the old one's scripts and styles. Other requests go on as
// they are, and the browser learns of the new build from the answer
// (static/js/utils/build.js). A full load names no build, so it is never sent
// on in its turn.
func loadNewBuild(w http.ResponseWriter, r *http.Request) bool {
	restores := r.Header.Get("HX-History-Restore-Request") == "true"
	if !restores && r.Header.Get("HX-Request") != "true" {
		return false
	}
	w.Header().Set(asset.BuildHeader, asset.BuildID())

	page := r.Header.Get(asset.BuildHeader)
	if page == "" || page == asset.BuildID() || r.Method != http.MethodGet {
		return false
	}
	switch {
	case restores:
		// Back and Forward have moved the address already.
		w.Header().Set("HX-Refresh", "true")
	case strings.HasSuffix(r.Header.Get("HX-Target"), "#content"):
		w.Header().Set("HX-Redirect", r.URL.RequestURI())
	default:
		return false
	}
	// This empty answer has the page's own URL.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	return true
}
