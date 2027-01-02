package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"
)

const compressionMinSize = 512

// gzipWriters holds writers between responses. A new gzip writer allocates
// its whole compression state, several hundred kilobytes, so making one for
// every compressed page cost more memory than the page itself.
var gzipWriters = sync.Pool{
	New: func() any { return gzip.NewWriter(io.Discard) },
}

// Compression gzip-compresses larger panel responses when the client supports
// it. Place it before Spa so it wraps the final response body.
func Compression(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !clientAcceptsGzip(r) || shouldSkipCompressionRequest(r) || isSpaCaptureWriter(w) {
			next.ServeHTTP(w, r)
			return
		}

		cw := &compressionResponseWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}
		completed := false
		defer func() {
			// While a panic unwinds, what is still buffered has not been sent;
			// leave it unsent so recovery can answer with a clean error.
			if completed {
				cw.Close()
			}
		}()

		next.ServeHTTP(cw, r)
		completed = true
	})
}

type compressionResponseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	buffer      []byte
	gzipWriter  *gzip.Writer
	passthrough bool
	compressing bool
	closed      bool
}

func (w *compressionResponseWriter) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}
	w.status = statusCode
}

func (w *compressionResponseWriter) Write(p []byte) (int, error) {
	if w.passthrough {
		w.writeHeaderIfNeeded()
		return w.ResponseWriter.Write(p)
	}
	if w.closed {
		return 0, io.ErrClosedPipe
	}
	if w.compressing {
		return w.gzipWriter.Write(p)
	}

	w.buffer = append(w.buffer, p...)
	if len(w.buffer) < compressionMinSize {
		return len(p), nil
	}

	if !w.canCompress() {
		w.passthrough = true
		w.writeHeaderIfNeeded()
		if _, err := w.ResponseWriter.Write(w.buffer); err != nil {
			return 0, err
		}
		w.buffer = nil
		return len(p), nil
	}

	w.startCompression()
	if _, err := w.gzipWriter.Write(w.buffer); err != nil {
		return 0, err
	}
	w.buffer = nil
	return len(p), nil
}

// Flush sends what has been written so far, or only the headers when that is
// nothing. They say how the body is sent, so that is settled first.
func (w *compressionResponseWriter) Flush() {
	if !w.compressing && !w.passthrough {
		if w.canCompress() {
			w.startCompression()
			_, _ = w.gzipWriter.Write(w.buffer)
		} else {
			w.passthrough = true
			w.writeHeaderIfNeeded()
			_, _ = w.ResponseWriter.Write(w.buffer)
		}
		w.buffer = nil
	}
	if w.gzipWriter != nil {
		_ = w.gzipWriter.Flush()
	}
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// discardUnsent drops the buffered start of the body while nothing has been
// written to the writer beneath.
func (w *compressionResponseWriter) discardUnsent() bool {
	if w.wroteHeader || w.compressing || w.passthrough {
		return false
	}
	w.buffer = nil
	w.status = http.StatusOK
	return true
}

func (w *compressionResponseWriter) Close() {
	if w.closed {
		return
	}
	if w.compressing {
		_ = w.gzipWriter.Close()
		// The writer goes back for the next response, holding nothing of
		// this one. A write after this point is refused, not compressed
		// into another response.
		w.gzipWriter.Reset(io.Discard)
		gzipWriters.Put(w.gzipWriter)
		w.gzipWriter = nil
		w.closed = true
		return
	}
	if len(w.buffer) > 0 {
		w.passthrough = true
		w.writeHeaderIfNeeded()
		_, _ = w.ResponseWriter.Write(w.buffer)
		return
	}
	if w.wroteHeader {
		return
	}
	if w.status != http.StatusOK {
		w.writeHeaderIfNeeded()
	}
}

func (w *compressionResponseWriter) startCompression() {
	if w.compressing {
		return
	}
	headers := w.Header()
	headers.Del("Content-Length")
	headers.Set("Content-Encoding", "gzip")
	headers.Add("Vary", "Accept-Encoding")
	w.writeHeaderIfNeeded()
	w.gzipWriter = gzipWriters.Get().(*gzip.Writer)
	w.gzipWriter.Reset(w.ResponseWriter)
	w.compressing = true
}

func (w *compressionResponseWriter) writeHeaderIfNeeded() {
	if w.wroteHeader {
		return
	}
	w.ResponseWriter.WriteHeader(w.status)
	w.wroteHeader = true
}

func (w *compressionResponseWriter) canCompress() bool {
	if w.status < http.StatusOK || w.status == http.StatusNoContent || w.status == http.StatusNotModified {
		return false
	}
	headers := w.Header()
	if headers.Get("Content-Encoding") != "" {
		return false
	}
	contentType := headers.Get("Content-Type")
	if contentType == "" && len(w.buffer) > 0 {
		contentType = http.DetectContentType(w.buffer)
		headers.Set("Content-Type", contentType)
	}
	return isCompressibleContentType(contentType)
}

func clientAcceptsGzip(r *http.Request) bool {
	for _, encoding := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		if strings.TrimSpace(strings.Split(encoding, ";")[0]) == "gzip" {
			return true
		}
	}
	return false
}

func shouldSkipCompressionRequest(r *http.Request) bool {
	if r.Method == http.MethodHead || r.Header.Get("Range") != "" {
		return true
	}
	if strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/event-stream") {
		return true
	}
	if strings.EqualFold(r.Header.Get("Connection"), "upgrade") {
		return true
	}
	return false
}

// isSpaCaptureWriter reports whether w is Spa's capture writer, looking
// through writers that wrap it (recovery, error pages) via Unwrap.
func isSpaCaptureWriter(w http.ResponseWriter) bool {
	for w != nil {
		if _, ok := w.(*responseWriter); ok {
			return true
		}
		unwrapper, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			return false
		}
		w = unwrapper.Unwrap()
	}
	return false
}

func isCompressibleContentType(contentType string) bool {
	contentType = strings.ToLower(contentType)
	return strings.HasPrefix(contentType, "text/") ||
		strings.Contains(contentType, "json") ||
		strings.Contains(contentType, "xml") ||
		strings.Contains(contentType, "javascript") ||
		strings.Contains(contentType, "wasm")
}
