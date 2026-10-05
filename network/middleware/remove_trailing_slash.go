package middleware

import (
	"net/http"
	"strings"
)

// RemoveTrailingSlash permanently redirects any request whose URL path ends
// with a trailing slash (other than the root "/") to the same path without
// the trailing slash, preserving the query string. This normalizes routing
// and avoids duplicate-content issues with ServeMux's two-entry registration.
func RemoveTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.EscapedPath()
		if path != "/" && len(path) > 1 && path[len(path)-1] == '/' {
			// In front of the mux the path is the raw request target, so
			// "//evil.example/" would become the protocol-relative
			// "//evil.example". Browsers read a backslash as a slash too, so
			// the target starts with exactly one "/" and stays on this site.
			newPath := "/" + strings.TrimLeft(path[:len(path)-1], `/\`)
			if r.URL.RawQuery != "" {
				newPath += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, newPath, http.StatusMovedPermanently)
			return
		}

		next.ServeHTTP(w, r)
	})
}
