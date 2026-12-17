package notification

import (
	stdcontext "context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/security/csp"
)

// InResponse is middleware that ends the response to an htmx request with the
// toasts the request sent (Send). The page's stream misses a toast sent
// before it has opened, while it reconnects, or once the browser has another
// anonymous ID than the one it opened with, and the person sees no answer to
// what they did; the response reaches the page that asked. The stream still
// takes the toast to the person's other pages, and a page shows it once.
//
// Panels and the app's standalone pages mount it closest to their handlers,
// so that Compression and the like see the whole body.
func InResponse(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("HX-Request") != "true" {
			next.ServeHTTP(w, r)
			return
		}
		sent := &responseToasts{}
		tracked := &responseWriter{ResponseWriter: w}
		next.ServeHTTP(tracked, r.WithContext(stdcontext.WithValue(r.Context(), responseToastsKey{}, sent)))
		if toasts := sent.take(); len(toasts) > 0 && tracked.takesToasts() {
			_, _ = w.Write(responseTail(toasts, csp.HTMXNonce(r.Context())))
		}
	})
}

type responseToastsKey struct{}

// responseToasts holds the toasts a request has sent, for its response.
type responseToasts struct {
	mu     sync.Mutex
	toasts []NotifySSE
	taken  bool
}

func responseToastsFrom(ctx stdcontext.Context) *responseToasts {
	if ctx == nil {
		return nil
	}
	sent, _ := ctx.Value(responseToastsKey{}).(*responseToasts)
	return sent
}

// add keeps toast for the response. Work that outlives its request sends too
// late for it; that toast goes over the stream alone.
func (s *responseToasts) add(toast NotifySSE) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.taken {
		s.toasts = append(s.toasts, toast)
	}
}

func (s *responseToasts) take() []NotifySSE {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.taken = true
	return s.toasts
}

// responseTail is the end of a response's body that carries toasts: a comment,
// which server_toasts.js takes off before htmx swaps the rest in. Base64
// keeps a toast's own text from ending it. In CSPMode it has the response's
// nonce, which tells it from a comment in what the page shows.
func responseTail(toasts []NotifySSE, nonce string) []byte {
	payload, err := json.Marshal(toasts)
	if err != nil {
		logger.Error("a response's notifications can't be encoded: %v", err)
		return nil
	}
	if nonce != "" {
		nonce = `nonce="` + nonce + `" `
	}
	return []byte("<!--iridium-toasts:" + nonce + base64.StdEncoding.EncodeToString(payload) + "-->")
}

// responseWriter notes whether a response's body can end with toasts. It
// reads the headers as the handler starts the body: Compression, around this
// writer, adds a Content-Encoding of its own from then on.
type responseWriter struct {
	http.ResponseWriter
	status  int
	hasBody bool
	page    bool // a body here is markup for the page
	sized   bool // its handler said how long the body is
}

func (w *responseWriter) start(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	header := w.Header()
	contentType := header.Get("Content-Type")
	w.page = (contentType == "" || strings.HasPrefix(contentType, "text/html")) &&
		header.Get("Content-Encoding") == "" && header.Get("Content-Disposition") == ""
	w.sized = header.Get("Content-Length") != ""
}

func (w *responseWriter) WriteHeader(status int) {
	if status >= http.StatusOK {
		w.start(status)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriter) Write(body []byte) (int, error) {
	w.start(http.StatusOK)
	w.hasBody = w.hasBody || len(body) > 0
	return w.ResponseWriter.Write(body)
}

func (w *responseWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap gives http.ResponseController the underlying writer.
func (w *responseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// takesToasts reports whether the response's body is markup for the page, or
// empty, and can still grow. A message, an empty error (which ErrorPages
// answers with a message), a file and an encoded body are left as they are.
func (w *responseWriter) takesToasts() bool {
	if w.sized {
		return false
	}
	if w.hasBody {
		return w.page
	}
	return w.status < http.StatusBadRequest
}
