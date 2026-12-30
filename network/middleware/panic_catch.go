package middleware

import (
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
)

// Recovery turns a panic in a later handler into a 500, or an aborted
// connection once part of the response has gone out, and reports it
// (config ErrorReporter) as a *report.Panic. List it first: ErrorPages answers
// the panics beneath it with the panel's error page, and Recovery those it
// can't and those of the routes ErrorPages doesn't wrap, with a plain message.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracked := &startedResponseWriter{ResponseWriter: w}
		defer func() {
			if value := recover(); value != nil {
				if value == http.ErrAbortHandler {
					panic(value)
				}
				reportPanic(r, value)
				if tracked.started && !discardUnsent(w) {
					// Part of the response (a compressed or streamed body) is
					// already on its way, and an error message now would be
					// appended to it. Abort the connection instead, so the
					// client sees a failed response rather than a garbled one.
					panic(http.ErrAbortHandler)
				}
				dropHandlerHeaders(w.Header())
				i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(tracked, r)
	})
}

// reportedPanic is a panic that was reported by a middleware that couldn't
// answer it, on its way to one that may.
type reportedPanic struct{ *report.Panic }

// reportPanic reports a recovered panic, with the stack it is still on, unless
// a middleware beneath already has.
func reportPanic(r *http.Request, value any) reportedPanic {
	if reported, ok := value.(reportedPanic); ok {
		return reported
	}
	reported := reportedPanic{&report.Panic{Value: value, Stack: debug.Stack()}}
	report.Error(r, reported.Panic)
	return reported
}

// dropHandlerHeaders removes the headers a panicking handler set for the
// response it did not finish: sent with the 500, htmx would still follow
// HX-Redirect or HX-Location and fire HX-Trigger's events (a success toast),
// and Content-Disposition would describe a body that is not there.
func dropHandlerHeaders(header http.Header) {
	for key := range header {
		canonical := http.CanonicalHeaderKey(key)
		if strings.HasPrefix(canonical, "Hx-") || canonical == "Content-Disposition" {
			delete(header, key)
		}
	}
}

// unsentDiscarder is a writer that holds back what it is given (Spa's page
// capture, ErrorPages' held error, Compression's first bytes) and can drop it
// while none of it has reached the client.
type unsentDiscarder interface {
	discardUnsent() bool
}

// discardUnsent drops what a panicking handler wrote to w, reporting whether
// nothing of it had been sent, so the error can still replace it.
func discardUnsent(w http.ResponseWriter) bool {
	discarder, ok := w.(unsentDiscarder)
	return ok && discarder.discardUnsent()
}

// startedResponseWriter records whether a response has started (its status
// or any of its body written), passing everything through.
type startedResponseWriter struct {
	http.ResponseWriter
	started bool
}

func (w *startedResponseWriter) WriteHeader(statusCode int) {
	if statusCode >= http.StatusOK {
		w.started = true
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *startedResponseWriter) Write(b []byte) (int, error) {
	w.started = true
	return w.ResponseWriter.Write(b)
}

func (w *startedResponseWriter) Flush() {
	w.started = true
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap gives http.ResponseController the underlying writer.
func (w *startedResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
