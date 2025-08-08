package middleware

import "net/http"

func RemoveTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Pattern != "/" && len(r.Pattern) > 1 && r.Pattern[len(r.Pattern)-1] == '/' {
			newPath := r.Pattern[:len(r.Pattern)-1]
			if r.URL.RawQuery != "" {
				newPath += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, newPath, http.StatusMovedPermanently)
			return
		}

		next.ServeHTTP(w, r)
	})
}
