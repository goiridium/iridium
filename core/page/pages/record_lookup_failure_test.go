package pages_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/page/pages"
)

type lookupModel struct{ ID uint }

type failingLookups struct {
	driver.IDriver[lookupModel]
	err error
}

func (d failingLookups) FindByID(context.Context, string, ...string) (*lookupModel, error) {
	return nil, d.err
}

type errorLines struct {
	mu    sync.Mutex
	lines []string
}

func (l *errorLines) Debug(string, ...any) {}
func (l *errorLines) Info(string, ...any)  {}
func (l *errorLines) Warn(string, ...any)  {}
func (l *errorLines) Error(msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(msg, args...))
}

// An edit page whose record the database couldn't be asked for (a table name
// it refused) answered 404, and the record it was opened for read as missing.
func TestARecordPageWhoseLookupFailsIsAServerError(t *testing.T) {
	log, previous := &errorLines{}, logger.Log
	logger.SetLogger(log)
	t.Cleanup(func() { logger.SetLogger(previous) })

	for name, authorize := range map[string]bool{"open": false, "with Authorize": true} {
		for err, want := range map[error]int{
			driver.ErrNotFound:                  http.StatusNotFound,
			errors.New("syntax error at group"): http.StatusInternalServerError,
		} {
			t.Run(fmt.Sprintf("%s, %v", name, err), func(t *testing.T) {
				log.lines = nil
				page := pages.NewPanelFormRecordPage("Edit", "/{id}/edit", form.New[lookupModel](failingLookups{err: err}))
				if authorize {
					page.Authorize(auth.AllowWhen(func(*ctxpanel.PanelPageRecord[lookupModel]) bool { return true }))
				}
				response, panicked := servePage(t, page, http.MethodGet, "/7/edit")
				if panicked != nil || response.Code != want {
					t.Errorf("status %d, panic %v; want %d", response.Code, panicked, want)
				}
				logged := strings.Contains(strings.Join(log.lines, "\n"), "syntax error at group")
				if logged != (want == http.StatusInternalServerError) {
					t.Errorf("logged as errors: %q", log.lines)
				}
			})
		}
	}
}
