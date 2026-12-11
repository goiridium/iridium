package report_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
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
