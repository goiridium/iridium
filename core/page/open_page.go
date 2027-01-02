package page

import (
	"context"
	"net/http"
	"sync"
)

type letsInKey struct{}

// MarkOpen marks each request as one for a page that skips the panel's sign-in
// (SkipAuth). letsIn reports whether what the page skips would let the
// request's user through. It is asked once for a request, and only when the
// page shows something that leads behind it (LetsIn). A request that is marked
// already keeps its mark.
func MarkOpen(letsIn func(r *http.Request) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if openMark(r) != nil {
				next.ServeHTTP(w, r)
				return
			}
			var once sync.Once
			in := false
			ask := func(r *http.Request) bool {
				once.Do(func() {
					// Without the mark, so that what answers can't ask again.
					in = letsIn(withOpenMark(r, nil))
				})
				return in
			}
			next.ServeHTTP(w, withOpenMark(r, ask))
		})
	}
}

// LetsIn reports whether the panel's sign-in lets the user of r through. It
// has, unless r is for a page that skips it: what is shown around that page's
// own content, such as the sidebar, leaves out for a guest what needs the
// sign-in.
func LetsIn(r *http.Request) bool {
	if r == nil {
		return true
	}
	ask := openMark(r)
	return ask == nil || ask(r)
}

func openMark(r *http.Request) func(*http.Request) bool {
	ask, _ := r.Context().Value(letsInKey{}).(func(*http.Request) bool)
	return ask
}

func withOpenMark(r *http.Request, ask func(*http.Request) bool) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), letsInKey{}, ask))
}
