package report_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/internal/apptest"
)

// reported is what an ErrorReporter was told.
type reported struct {
	requests []*http.Request
	errors   []error
}

func useReporter(t *testing.T, reporter func(r *http.Request, err error)) {
	t.Helper()
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().ErrorReporter = reporter
}

func recordReports(t *testing.T) *reported {
	got := &reported{}
	useReporter(t, func(r *http.Request, err error) {
		got.requests = append(got.requests, r)
		got.errors = append(got.errors, err)
	})
	return got
}

// logged keeps the lines the logger is given.
type logged struct{ lines []string }

func (l *logged) keep(msg string, args ...any) { l.lines = append(l.lines, fmt.Sprintf(msg, args...)) }

func (l *logged) Debug(msg string, args ...any) { l.keep(msg, args...) }
func (l *logged) Info(msg string, args ...any)  { l.keep(msg, args...) }
func (l *logged) Warn(msg string, args ...any)  { l.keep(msg, args...) }
func (l *logged) Error(msg string, args ...any) { l.keep(msg, args...) }

type gone struct{}

func (gone) Error() string   { return "record 7 is gone" }
func (gone) HTTPStatus() int { return http.StatusNotFound }

// A server error is handed to the app's reporter with its request, its cause
// kept; a client's error (a record that is gone) is not, and nothing is for
// no error.
func TestServerErrorsReachTheReporter(t *testing.T) {
	got := recordReports(t)
	request := httptest.NewRequest(http.MethodPost, "/admin/orders", nil)
	cause := errors.New("connection refused")

	report.Failed(request, "table data resolve", cause)
	report.Failed(request, "table data resolve", gone{})
	report.Failed(request, "table data resolve", nil)
	report.Error(request, nil)

	if len(got.errors) != 1 || got.requests[0] != request {
		t.Fatalf("reported %v; want the server error alone, with its request", got.errors)
	}
	if !errors.Is(got.errors[0], cause) || got.errors[0].Error() != "table data resolve failed: connection refused" {
		t.Fatalf("reported %q, want the cause kept and what failed named", got.errors[0])
	}
	if report.Status(gone{}) != http.StatusNotFound || report.Status(cause) != http.StatusInternalServerError {
		t.Fatal("Status doesn't read the status an error declares")
	}
}

// A browser drops a request it no longer needs (the live update before the
// last one), and the query it was waiting for fails with that: no failure to
// report.
func TestACancelledRequestIsNotReported(t *testing.T) {
	got := recordReports(t)
	ctx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodPost, "/admin/orders", nil).WithContext(ctx)
	cancelled := fmt.Errorf("find record: %w", context.Canceled)

	report.Failed(request, "form live update", cancelled)
	if len(got.errors) != 1 {
		t.Fatalf("reported %v; a cancellation the browser didn't ask for is a failure", got.errors)
	}
	cancel()
	report.Failed(request, "form live update", cancelled)
	report.Failed(request, "form live update", errors.New("connection refused"))
	if len(got.errors) != 2 || errors.Is(got.errors[1], context.Canceled) {
		t.Fatalf("reported %v, want the failure that isn't the cancellation", got.errors)
	}
}

// A line said what failed but not where: "form action failed" and the
// driver's words, with nothing to tell one form from another. It names the
// route by its pattern, as the address may hold a secret.
func TestTheLogNamesTheRoute(t *testing.T) {
	recordReports(t)
	log, previous, previousLevel := &logged{}, logger.Log, logger.GetLevel()
	logger.SetLogger(log)
	logger.SetLevel(config.LogLevelWarn)
	t.Cleanup(func() {
		logger.SetLogger(previous)
		logger.SetLevel(previousLevel)
	})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /reset/{token}", func(_ http.ResponseWriter, r *http.Request) {
		report.Failed(r, "form action", errors.New("duplicate key"))
		report.Failed(r, "form action", gone{})
		report.Error(r, &report.Panic{Value: "boom", Stack: []byte("goroutine 1")})
	})
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/reset/a-secret", nil))
	report.Error(httptest.NewRequest(http.MethodGet, "/a-secret", nil), errors.New("no route"))
	report.Error(nil, errors.New("no request"))

	want := []string{
		"form action failed: duplicate key (POST /reset/{token})",
		"form action failed (404): record 7 is gone (POST /reset/{token})",
		"panic: boom (POST /reset/{token})\ngoroutine 1",
		"no route",
		"no request",
	}
	if !slices.Equal(log.lines, want) {
		t.Fatalf("logged %q, want %q", log.lines, want)
	}
}

// A reporter that panics doesn't take the request with it.
func TestAPanickingReporterIsLeftOut(t *testing.T) {
	useReporter(t, func(*http.Request, error) { panic("tracker unreachable") })
	report.Error(httptest.NewRequest(http.MethodGet, "/", nil), errors.New("render failed"))
}

// A panic is reported with its stack, and as the error it was, if it was one.
func TestPanicUnwrapsToTheErrorItWas(t *testing.T) {
	cause := errors.New("nil map")
	p := &report.Panic{Value: cause, Stack: []byte("goroutine 1")}
	if !errors.Is(p, cause) || p.Error() != "panic: nil map" {
		t.Fatalf("Panic %q doesn't unwrap to its error", p)
	}
	if (&report.Panic{Value: "boom"}).Unwrap() != nil {
		t.Fatal("a panic with a string unwrapped to an error")
	}
}
