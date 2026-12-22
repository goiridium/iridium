// Package report hands the errors that fail requests to the app's error
// reporter (config ErrorReporter), after logging them: a panic Recovery or
// ErrorPages caught, a guard, driver or render that failed, a callback's
// error.
package report

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

// Error logs err, the cause of a server error that answers r, and hands it to
// the app's ErrorReporter. A reporter that panics is logged and left out. r
// may be nil for an error outside a request.
func Error(r *http.Request, err error) {
	if err == nil {
		return
	}
	var p *Panic
	if errors.As(err, &p) {
		logger.Error("%v\n%s", err, p.Stack)
	} else {
		logger.Error("%v", err)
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
// a warning. what says what failed, as in "table render".
func Failed(r *http.Request, what string, err error) {
	if err == nil {
		return
	}
	if status := Status(err); status < http.StatusInternalServerError {
		logger.Warn("%s failed (%d): %v", what, status, err)
		return
	}
	Error(r, fmt.Errorf("%s failed: %w", what, err))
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

// Panic is a panic Recovery or ErrorPages caught, reported as an error. Unwrap gives the
// panic's value when it is an error.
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
