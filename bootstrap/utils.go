package bootstrap

import "net/http"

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
