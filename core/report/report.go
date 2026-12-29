// Package report hands the errors that fail requests to the app's error
// reporter (config ErrorReporter), after logging them: a panic Recovery or
// ErrorPages caught, a guard, driver or render that failed, a callback's
// error.
package report

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

// Error logs err, the cause of a server error that answers r, with r's route
// (the form or action that failed), and hands it to the app's ErrorReporter.
// The user is shown only a general message. A reporter that panics is logged
// and left out. r may be nil for an error outside a request.
func Error(r *http.Request, err error) {
	if err == nil {
		return
	}
	var p *Panic
	if errors.As(err, &p) {
		logger.Error("%v%s\n%s", err, route(r), p.Stack)
	} else {
		logger.Error("%v%s", err, route(r))
	}
	var cfg *config.IridiumConfig
	if r != nil {
		cfg = config.From(r.Context())
	} else {
		cfg = config.From(nil)
	}
	if cfg.ErrorReporter == nil {
		return
	}
	defer func() {
		if v := recover(); v != nil {
			logger.Error("the app's ErrorReporter panicked: %v\n%s", v, debug.Stack())
		}
	}()
	cfg.ErrorReporter(r, err)
}

// Errorf is Error with an error made as fmt.Errorf makes one: wrap the cause
// with %w to keep it for the reporter (errors.Is, errors.As).
func Errorf(r *http.Request, format string, args ...any) {
	Error(r, fmt.Errorf(format, args...))
}

// Failed is for err, which answers r with the status it declares, as
// coreNet.ErrorStatus has it: a server error is reported as Error reports
// one, and a client's (a record that is gone, an expired form) is logged as
// a warning. One that is only the request being cancelled (Cancelled), as
// when the browser drops a lookup it no longer needs, is logged for debugging.
// what says what failed, as in "table render".
func Failed(r *http.Request, what string, err error) {
	if err == nil {
		return
	}
	if Cancelled(r) && errors.Is(err, context.Canceled) {
		logger.Debug("%s was cut short, as its request was cancelled: %v%s", what, err, route(r))
		return
	}
	if status := Status(err); status < http.StatusInternalServerError {
		logger.Warn("%s failed (%d): %v%s", what, status, err, route(r))
		return
	}
	Error(r, fmt.Errorf("%s failed: %w", what, err))
}

// route names the route r came through, to end a log line with (nothing
// without one). It is the route's pattern, as the address may hold a secret,
// such as a reset link's token.
func route(r *http.Request) string {
	if r == nil || r.Pattern == "" {
		return ""
	}
	return " (" + r.Pattern + ")"
}

// Cancelled reports whether r's client stopped waiting for it: its browser
// went to another page, or closed. What the request was doing was cut short
// then, which is no failure to report.
func Cancelled(r *http.Request) bool {
	return r != nil && errors.Is(r.Context().Err(), context.Canceled)
}

// Status is the HTTP status err answers a request with: the client error
// or server error it declares (an HTTPStatus method), or 500.
// coreNet.ErrorStatus is this.
func Status(err error) int {
	var declared interface{ HTTPStatus() int }
	if errors.As(err, &declared) {
		if status := declared.HTTPStatus(); status >= http.StatusBadRequest && status <= 599 {
			return status
		}
	}
	return http.StatusInternalServerError
}

// Panic is a panic Recovery or ErrorPages caught, reported as an error. Unwrap
// gives the panic's value when it is an error.
type Panic struct {
	// Value is what was passed to panic.
	Value any
	// Stack is the panicking goroutine's stack (runtime/debug.Stack).
	Stack []byte
}

func (p *Panic) Error() string {
	return fmt.Sprintf("panic: %v", p.Value)
}

func (p *Panic) Unwrap() error {
	err, _ := p.Value.(error)
	return err
}
