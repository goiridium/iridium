package middleware

import "net/http"

// RemoveTrailingSlash permanently redirects any request whose URL path ends
// with a trailing slash (other than the root "/") to the same path without
// the trailing slash, preserving the query string. This normalizes routing
// and avoids duplicate-content issues with ServeMux's two-entry registration.
func RemoveTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path != "/" && len(path) > 1 && path[len(path)-1] == '/' {
			newPath := path[:len(path)-1]
			if r.URL.RawQuery != "" {
				newPath += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, newPath, http.StatusMovedPermanently)
			return
		}

		next.ServeHTTP(w, r)
	})
}
