package table

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/network/wrapper"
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
	h := &actionRecordsHarness{server: http.NewServeMux(), calls: map[string][]uint{}}
	record := func(name string) func(*ctxTable.TableRowAction[tableDriverContextModel]) error {
		return func(ctx *ctxTable.TableRowAction[tableDriverContextModel]) error {
			h.calls[name] = append(h.calls[name], ctx.Model.ID)
			return nil
		}
	}

	definition := NewTable[tableDriverContextModel](nil).
		FEID("events").
		RowActions(tableAction.NewRowActionResolvable[tableDriverContextModel]("archive", nil).Callback(record("row"))).
		BulkActions(tableAction.NewBulkActionResolvable[tableDriverContextModel]("archive-all", nil).
			Callback(func(ctx *ctxTable.TableBulkAction[tableDriverContextModel]) error {
				for _, m := range ctx.Models {
					h.calls["bulk"] = append(h.calls["bulk"], m.ID)
				}
				return nil
			})).
		GroupedActions(tableAction.NewRowGroupedActionsResolvable[tableDriverContextModel]().MenuActions(
			actions.NewMenuActionResolvable[*ctxTable.TableRowAction[tableDriverContextModel], tableDriverContextModel]("pin").
				Callback(record("menu")),
		)).
		Click(record("click")).
		DriverFn(func(*ctxDriver.TableResolve) (driver.IDriver[tableDriverContextModel], error) {
			return slicedriver.NewSliceDriver(&rows, nil), nil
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

func withID(route, id string) string { return strings.Replace(route, "{id}", id, 1) }

// Table actions used to copy the table's driver when they were attached, so
// NewTable(nil).RowActions(...).DriverFn(...) left every action without a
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
// into a 500. A bulk selection containing a vanished row returned 500.
func TestTableActionsOnMissingRecordReturnNotFound(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })

	h := newActionRecordsHarness(t, []tableDriverContextModel{{ID: 1, Name: "kept"}})
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"row":   h.post(t, withID(h.mux.route(t, "/archive"), "99"), nil),
		"menu":  h.post(t, withID(h.mux.route(t, "/pin"), "99"), nil),
		"click": h.post(t, withID(h.mux.route(t, "/row-click"), "99"), nil),
		"bulk":  h.post(t, h.mux.route(t, "/archive-all"), url.Values{"ids": {"1,99"}}),
	} {
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s action on missing record: status %d, want 404 (body %q)", name, rec.Code, rec.Body.String())
		}
	}
	if len(h.calls) != 0 {
		t.Fatalf("no callback may run when a record is missing, got %v", h.calls)
	}
}
