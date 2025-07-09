package middleware

import (
	"net/http"
	"strings"
)

func Spa(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always serve admin routes normally
		if strings.HasSuffix(r.URL.Path, "/admin") {
			next.ServeHTTP(w, r)
			return
		}

		// Serve static files normally
		if strings.Contains(r.URL.Path, ".") {
			next.ServeHTTP(w, r)
			return
		}

		// For root path, redirect to admin
		if strings.Contains(r.URL.Path, "/admin/") && r.Header.Get("HX-Request") != "true" {
			http.Redirect(w, r, "/admin", http.StatusTemporaryRedirect)
			return
		}

		// For any other path, serve normally or 404
		next.ServeHTTP(w, r)
	})

}
