package panel

import (
	"context"
	"net/http"

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
)

// letsThrough returns whether middleware, which a page skips, would let the
// user of a request for that page through (page.MarkOpen). It is asked with a
// copy of the request, as if for another page, and its answer is dropped.
func letsThrough(middleware []func(http.Handler) http.Handler) func(r *http.Request) bool {
	return func(r *http.Request) bool {
		// Without a broker, as authorizeSSE asks it.
		ctx := context.WithValue(sse.NewContext(r.Context(), nil), ctxkeys.LoginPage, false)
		ask := r.Clone(ctx)
		ask.Pattern = ""
		ask.Body = http.NoBody
		// Nothing renders the panel around the answer, or renews a session
		// whose new cookie would be dropped with it.
		ask.Header.Set("Wrap", "false")
		ask.Header.Set(routes.BackgroundHeader, "true")

		through := false
		tools.ChainHandlers(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { through = true }), middleware...).
			ServeHTTP(&discardResponseWriter{header: http.Header{}}, ask)
		return through
	}
}
