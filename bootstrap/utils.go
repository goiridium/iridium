package bootstrap

import (
	"bufio"
	"errors"
	"net"
	"net/http"
)

// trackedResponseWriter wraps http.ResponseWriter to track if headers were written
// We check this for actions. Often people forget to write response headers in their
// callback methods, so we'll do basic ones for them if none where specified.
type trackedResponseWriter struct {
	http.ResponseWriter
	headersWritten bool
}

func (w *trackedResponseWriter) Write(b []byte) (int, error) {
	w.headersWritten = true
	return w.ResponseWriter.Write(b)
}

func (w *trackedResponseWriter) WriteHeader(statusCode int) {
	w.headersWritten = true
	w.ResponseWriter.WriteHeader(statusCode)
}

// Flush delegates to the underlying writer when it supports flushing. Without
// this, wrapping an SSE handler in a trackedResponseWriter silently breaks
// streaming because type assertions on the embedded interface check the
// wrapper's own method set, not the inner concrete type.
func (w *trackedResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Hijack delegates to the underlying writer when it supports hijacking.
// Required for websocket upgrades from action callbacks.
func (w *trackedResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := w.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, errors.New("trackedResponseWriter: underlying writer does not implement http.Hijacker")
}
