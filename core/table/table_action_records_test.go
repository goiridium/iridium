package table

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/apptest"
	routes2 "github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/wrapper"
)

type recordingMux struct {
	*wrapper.GeneralMux
	patterns []string
}

func (m *recordingMux) HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request)) {
	m.patterns = append(m.patterns, pattern)
	m.GeneralMux.HandleFunc(pattern, handler)
}

func (m *recordingMux) route(t *testing.T, suffix string) string {
	t.Helper()
	for _, pattern := range m.patterns {
		if strings.HasSuffix(pattern, suffix) {
			return strings.TrimPrefix(pattern, http.MethodPost+" ")
		}
	}
	t.Fatalf("no route ending in %q among %v", suffix, m.patterns)
	return ""
}

type actionRecordsHarness struct {
	server *http.ServeMux
	mux    *recordingMux
	calls  map[string][]uint
}

// newActionRecordsHarness declares every action BEFORE DriverFn, which is the
// order that used to leave the actions with a nil driver.
func newActionRecordsHarness(t *testing.T, rows []tableDriverContextModel) *actionRecordsHarness {
	t.Helper()
	return newActionRecordsHarnessWithDriver(t, slicedriver.New(&rows, nil))
}

func newActionRecordsHarnessWithDriver(t *testing.T, modelDriver driver.IDriver[tableDriverContextModel]) *actionRecordsHarness {
	t.Helper()
	h := &actionRecordsHarness{server: http.NewServeMux(), calls: map[string][]uint{}}
	record := func(name string) func(*ctxtable.TableRowAction[tableDriverContextModel]) error {
		return func(ctx *ctxtable.TableRowAction[tableDriverContextModel]) error {
			h.calls[name] = append(h.calls[name], ctx.Model.ID)
			return nil
		}
	}

	definition := New[tableDriverContextModel](nil).
		ID("events").
		RowActions(tableactions.NewRowAction[tableDriverContextModel]("archive").Callback(record("row"))).
		BulkActions(tableactions.NewBulkAction[tableDriverContextModel]("archive-all").
			Callback(func(ctx *ctxtable.TableBulkAction[tableDriverContextModel]) error {
				for _, m := range ctx.Models {
					h.calls["bulk"] = append(h.calls["bulk"], m.ID)
				}
				return nil
			})).
		GroupedActions(tableactions.NewRowGroupedActions[tableDriverContextModel]().MenuActions(
			actions.NewMenuAction[*ctxtable.TableRowAction[tableDriverContextModel], tableDriverContextModel]("pin").
				Callback(record("menu")),
		)).
		Click(record("click")).
		DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[tableDriverContextModel], error) {
			return modelDriver, nil
		})

	h.mux = &recordingMux{GeneralMux: wrapper.NewGeneralMux(h.server)}
	definition.Actionable.Execute(h.mux)
	return h
}

func (h *actionRecordsHarness) post(t *testing.T, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("POST %s panicked: %v", path, r)
		}
	}()
	h.server.ServeHTTP(rec, req)
	return rec
}

func withID(route, id string) string {
	return strings.Replace(route, "{"+routes2.TableRowParam+"}", id, 1)
}

// Table actions used to copy the table's driver when they were attached, so
// New(nil).RowActions(...).DriverFn(...) left every action without a
// driver ("row action requires a driver", or an assert panic in development).
func TestTableActionsUseDriverConfiguredAfterThem(t *testing.T) {
	rows := []tableDriverContextModel{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}}
	h := newActionRecordsHarness(t, rows)

	for name, path := range map[string]string{
		"row":   withID(h.mux.route(t, "/archive"), "2"),
		"menu":  withID(h.mux.route(t, "/pin"), "2"),
		"click": withID(h.mux.route(t, "/row-click"), "2"),
	} {
		if rec := h.post(t, path, nil); rec.Code != http.StatusOK {
			t.Fatalf("%s action: status %d, body %q", name, rec.Code, rec.Body.String())
		}
	}
	if rec := h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"1,2"}}); rec.Code != http.StatusOK {
		t.Fatalf("bulk action: status %d, body %q", rec.Code, rec.Body.String())
	}

	for name, want := range map[string][]uint{"row": {2}, "menu": {2}, "click": {2}, "bulk": {1, 2}} {
		got := h.calls[name]
		if len(got) != len(want) || got[0] != want[0] || got[len(got)-1] != want[len(want)-1] {
			t.Errorf("%s callback models = %v, want %v", name, got, want)
		}
	}
}

// A row can disappear between render and click (another user deleted it,
// or a live table dropped it). The lookup failure used to be a logger.Assert,
// which panics whenever AppEnv is not production, turning the expected 404
// into a 500. A bulk selection whose rows have all vanished returned 500.
func TestTableActionsOnMissingRecordReturnNotFound(t *testing.T) {
	previous := logger.Asserts()
	logger.SetAsserts(true)
	t.Cleanup(func() { logger.SetAsserts(previous) })

	h := newActionRecordsHarness(t, []tableDriverContextModel{{ID: 1, Name: "kept"}})
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"row":   h.post(t, withID(h.mux.route(t, "/archive"), "99"), nil),
		"menu":  h.post(t, withID(h.mux.route(t, "/pin"), "99"), nil),
		"click": h.post(t, withID(h.mux.route(t, "/row-click"), "99"), nil),
		"bulk":  h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"98,99"}}),
	} {
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s action on missing record: status %d, want 404 (body %q)", name, rec.Code, rec.Body.String())
		}
		// It said "Page not found" over the page the person was still on, and
		// left the row in the table to be tried again.
		if got := strings.TrimSpace(rec.Body.String()); got != "This record no longer exists. It may have been deleted." {
			t.Errorf("%s action on missing record says %q", name, got)
		}
		if got := rec.Header().Get("HX-Trigger"); !strings.Contains(got, `"refresh-table"`) {
			t.Errorf("%s action on missing record leaves its row in the table: HX-Trigger %q", name, got)
		}
	}
	if len(h.calls) != 0 {
		t.Fatalf("no callback may run when a record is missing, got %v", h.calls)
	}
}

type bulkSkipNotice struct {
	Notify struct {
		Type        string `json:"type"`
		Message     string `json:"message"`
		Description string `json:"description"`
	} `json:"notify"`
}

// Selected rows can vanish before a bulk action runs: deleted by another
// user, auto-removed, or moved out of the table's scope. The action used to
// fail for the whole selection. It now runs on the rows that still exist and
// warns that the others were skipped.
func TestBulkActionSkipsSelectedRowsThatNoLongerExist(t *testing.T) {
	rows := []tableDriverContextModel{{ID: 1, Name: "kept"}, {ID: 2, Name: "kept"}, {ID: 3, Name: "left scope"}}
	scoped := slicedriver.New(&rows, nil).
		WithGlobalQuery(func(get func(i int) *tableDriverContextModel, n int) []int {
			indices := make([]int, 0, n)
			for i := 0; i < n; i++ {
				if get(i).Name == "kept" {
					indices = append(indices, i)
				}
			}
			return indices
		})
	h := newActionRecordsHarnessWithDriver(t, scoped)

	rec := h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"1,99,3,2"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	if got := h.calls["bulk"]; len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("bulk callback models = %v, want [1 2]", got)
	}
	var notice bulkSkipNotice
	if err := json.Unmarshal([]byte(rec.Header().Get("HX-Trigger")), &notice); err != nil {
		t.Fatalf("HX-Trigger %q: %v", rec.Header().Get("HX-Trigger"), err)
	}
	if notice.Notify.Type != "warning" || notice.Notify.Message == "" ||
		notice.Notify.Description != i18n.T("ui.table.bulk_rows_skipped", 2) {
		t.Fatalf("skip notice = %+v, want a warning counting 2 skipped rows", notice.Notify)
	}

	// A selection where every row still exists raises no warning.
	h.calls = map[string][]uint{}
	rec = h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"1,2"}})
	if rec.Code != http.StatusOK || len(h.calls["bulk"]) != 2 {
		t.Fatalf("status %d, models %v", rec.Code, h.calls["bulk"])
	}
	if trigger := rec.Header().Get("HX-Trigger"); strings.Contains(trigger, "notify") {
		t.Fatalf("unexpected skip notice %q", trigger)
	}
}

type countingLookupDriver struct {
	driver.IDriver[tableDriverContextModel]
	lookups int
}

func (d *countingLookupDriver) FindByID(ctx context.Context, id string, fields ...string) (*tableDriverContextModel, error) {
	d.lookups++
	return d.IDriver.FindByID(ctx, id, fields...)
}

// A bulk action looked every posted ID up, one query each, before Authorize or
// Hidden could refuse the request, so one post with a million IDs ran a
// million lookups. A selection larger than the limit is now refused first.
func TestBulkActionRefusesAnOversizedSelectionBeforeLookingRowsUp(t *testing.T) {
	ids, counting, h := newBulkSelectionHarness(t, 1001)
	route := h.mux.route(t, "/archive-all")

	rec := h.post(t, route, url.Values{"ids": {strings.Join(ids, ",")}})
	if rec.Code != http.StatusBadRequest || counting.lookups != 0 || len(h.calls["bulk"]) != 0 {
		t.Fatalf("1001 selected rows: status %d, %d lookups, callback models %d; want 400 before any lookup", rec.Code, counting.lookups, len(h.calls["bulk"]))
	}
	if body := strings.TrimSpace(rec.Body.String()); body != i18n.T("errors.bulk_selection_too_large") {
		t.Fatalf("1001 selected rows: body %q, want the selection-too-large message", body)
	}

	// Repeats of one ID are one selected row.
	repeated := strings.TrimSuffix(strings.Repeat("7,", 5000), ",")
	if rec := h.post(t, route, url.Values{"ids": {repeated}}); rec.Code != http.StatusOK || len(h.calls["bulk"]) != 1 {
		t.Fatalf("one row posted 5000 times: status %d, callback models %d; want 200 on one row", rec.Code, len(h.calls["bulk"]))
	}

	h.calls = map[string][]uint{}
	if rec := h.post(t, route, url.Values{"ids": {strings.Join(ids[:1000], ",")}}); rec.Code != http.StatusOK || len(h.calls["bulk"]) != 1000 {
		t.Fatalf("1000 selected rows: status %d, callback models %d; want 200 on all of them", rec.Code, len(h.calls["bulk"]))
	}
}

// newBulkSelectionHarness serves a bulk action over n rows (IDs 1 to n)
// through a driver that counts its lookups.
func newBulkSelectionHarness(t *testing.T, n int) ([]string, *countingLookupDriver, *actionRecordsHarness) {
	t.Helper()
	rows := make([]tableDriverContextModel, 0, n)
	ids := make([]string, 0, n)
	for id := 1; id <= n; id++ {
		rows = append(rows, tableDriverContextModel{ID: uint(id), Name: "row"})
		ids = append(ids, strconv.Itoa(id))
	}
	counting := &countingLookupDriver{IDriver: slicedriver.New(&rows, nil)}
	return ids, counting, newActionRecordsHarnessWithDriver(t, counting)
}

func TestBulkActionSelectionLimitComesFromTheConfig(t *testing.T) {
	previous := apptest.Config().BulkActionMaxSelection
	t.Cleanup(func() { apptest.Config().BulkActionMaxSelection = previous })
	ids, counting, h := newBulkSelectionHarness(t, 1001)
	route := h.mux.route(t, "/archive-all")

	apptest.Config().BulkActionMaxSelection = 2000
	if rec := h.post(t, route, url.Values{"ids": {strings.Join(ids, ",")}}); rec.Code != http.StatusOK || len(h.calls["bulk"]) != 1001 {
		t.Fatalf("1001 selected rows under a limit of 2000: status %d, callback models %d; want 200", rec.Code, len(h.calls["bulk"]))
	}

	apptest.Config().BulkActionMaxSelection = 10
	counting.lookups = 0
	h.calls = map[string][]uint{}
	if rec := h.post(t, route, url.Values{"ids": {strings.Join(ids[:11], ",")}}); rec.Code != http.StatusBadRequest || counting.lookups != 0 {
		t.Fatalf("11 selected rows under a limit of 10: status %d, %d lookups; want 400 before any lookup", rec.Code, counting.lookups)
	}
}

type failingLookupDriver struct {
	driver.IDriver[tableDriverContextModel]
	failID string
}

func (d failingLookupDriver) FindByID(ctx context.Context, id string, relationships ...string) (*tableDriverContextModel, error) {
	if id == d.failID {
		return nil, errors.New("database unavailable")
	}
	return d.IDriver.FindByID(ctx, id, relationships...)
}

// Only rows the driver reports as missing are skipped. Any other lookup error
// is a real failure and must stop the whole action rather than silently
// shrinking the selection.
func TestBulkActionFailsWholeSelectionOnDriverError(t *testing.T) {
	rows := []tableDriverContextModel{{ID: 1, Name: "kept"}, {ID: 2, Name: "kept"}}
	h := newActionRecordsHarnessWithDriver(t, failingLookupDriver{
		IDriver: slicedriver.New(&rows, nil),
		failID:  "2",
	})

	rec := h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"1,2"}})
	if rec.Code < 400 {
		t.Fatalf("status %d, want the action rejected", rec.Code)
	}
	if len(h.calls) != 0 {
		t.Fatalf("callback must not run after a driver error, got %v", h.calls)
	}
}

type levelLogger struct {
	mu     sync.Mutex
	errors []string
}

func (l *levelLogger) Debug(string, ...any) {}
func (l *levelLogger) Info(string, ...any)  {}
func (l *levelLogger) Warn(string, ...any)  {}
func (l *levelLogger) Error(msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errors = append(l.errors, fmt.Sprintf(msg, args...))
}

// Row, menu, click and bulk actions answered every failed record lookup with
// 404, and the lookup was logged at debug level. That is right for a row that
// was deleted after the page rendered, but it also hid real driver failures
// (a database outage looked like stale rows).
func TestActionRecordLookupLogsDriverFailuresAsErrors(t *testing.T) {
	capture := &levelLogger{}
	previous := logger.Log
	logger.SetLogger(capture)
	t.Cleanup(func() { logger.SetLogger(previous) })
	previousLevel := logger.GetLevel()
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })

	rows := []tableDriverContextModel{{ID: 1, Name: "kept"}, {ID: 2, Name: "kept"}}
	h := newActionRecordsHarnessWithDriver(t, failingLookupDriver{
		IDriver: slicedriver.New(&rows, nil),
		failID:  "2",
	})

	// Missing rows: 404, nothing logged as an error.
	h.post(t, withID(h.mux.route(t, "/archive"), "99"), nil)
	h.post(t, withID(h.mux.route(t, "/pin"), "99"), nil)
	h.post(t, withID(h.mux.route(t, "/row-click"), "99"), nil)
	h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"99"}})
	if len(capture.errors) != 0 {
		t.Fatalf("a missing row was logged as an error: %v", capture.errors)
	}

	// Driver failures: still rejected, and every one logged as an error.
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"row":   h.post(t, withID(h.mux.route(t, "/archive"), "2"), nil),
		"menu":  h.post(t, withID(h.mux.route(t, "/pin"), "2"), nil),
		"click": h.post(t, withID(h.mux.route(t, "/row-click"), "2"), nil),
		"bulk":  h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"2"}}),
	} {
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s action: status %d, want 500", name, rec.Code)
		}
		if got := rec.Header().Get("HX-Trigger"); got != "" {
			t.Errorf("%s action: a lookup that failed refreshes the table: %q", name, got)
		}
	}
	logged := 0
	for _, msg := range capture.errors {
		if strings.Contains(msg, "database unavailable") {
			logged++
		}
	}
	if logged < 4 {
		t.Fatalf("driver failures logged as errors: %d of 4 (%v)", logged, capture.errors)
	}
	if len(h.calls) != 0 {
		t.Fatalf("no callback may run when the lookup failed, got %v", h.calls)
	}
}

// A row action's context said its Model "can be null", so callbacks checked
// it. A request for a record that isn't there never reaches the callback: it
// is answered with 404.
func TestRowActionsNeverRunWithoutTheirRecord(t *testing.T) {
	rows := []tableDriverContextModel{{ID: 1, Name: "one"}}
	h := newActionRecordsHarness(t, rows)

	for name, path := range map[string]string{
		"row":   withID(h.mux.route(t, "/archive"), "99"),
		"menu":  withID(h.mux.route(t, "/pin"), "99"),
		"click": withID(h.mux.route(t, "/row-click"), "99"),
	} {
		if rec := h.post(t, path, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s action on a missing record: status %d, want 404", name, rec.Code)
		}
	}
	if len(h.calls) != 0 {
		t.Errorf("an action ran without its record: %v", h.calls)
	}
}
