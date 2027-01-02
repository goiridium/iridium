package table

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/request"
)

func TestApplyTableRequestLifecycleLoadsThenMutatesPersistedState(t *testing.T) {
	req := httptest.NewRequest("GET", "/operators", nil)
	ctx := ctxdriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	loaded := request.TableRequest{Page: 3, PerPage: 25, Search: "saved"}
	saveCalled := false

	definition := New[struct{}](nil).
		ID("events").
		Persist().
		LoadTableStateUsing(func(_ *ctxdriver.Table, feID string) (*request.TableRequest, error) {
			if feID != "events" {
				t.Fatalf("unexpected FEID %q", feID)
			}
			return &loaded, nil
		}).
		SaveTableStateUsing(func(_ *ctxdriver.Table, _ string, _ request.TableRequest) error {
			saveCalled = true
			return nil
		}).
		OnTableRequest(func(_ *ctxdriver.Table, state request.TableRequest) request.TableRequest {
			if state.Search != "saved" {
				t.Fatalf("hook received search %q before persisted state", state.Search)
			}
			state.Sort = []request.TableSort{{Column: "DateStart", Direction: enum.SortDirectionAscending}}
			return state
		})

	applyTableRequestLifecycle(ctx, definition, "events")

	if saveCalled {
		t.Fatal("passive restore should not save table state")
	}
	if ctx.TableRequest.Page != 3 || ctx.TableRequest.Search != "saved" {
		t.Fatalf("persisted state was not restored: %#v", ctx.TableRequest)
	}
	if len(ctx.TableRequest.Sort) != 1 || ctx.TableRequest.Sort[0].Column != "DateStart" {
		t.Fatalf("hook mutation was not applied: %#v", ctx.TableRequest.Sort)
	}
}

func TestApplyTableRequestLifecycleExplicitStateWinsAndSavesMutation(t *testing.T) {
	req := httptest.NewRequest("GET", "/table/data?feid=events&search=incoming&sort%5BDateStart%5D=asc", nil)
	ctx := ctxdriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	loadCalled := false
	var saved request.TableRequest

	definition := New[struct{}](nil).
		Persist().
		LoadTableStateUsing(func(_ *ctxdriver.Table, _ string) (*request.TableRequest, error) {
			loadCalled = true
			return &request.TableRequest{Page: 1, PerPage: 10, Search: "persisted"}, nil
		}).
		SaveTableStateUsing(func(_ *ctxdriver.Table, feID string, state request.TableRequest) error {
			if feID != "events" {
				t.Fatalf("unexpected FEID %q", feID)
			}
			saved = state
			return nil
		}).
		OnTableRequest(func(_ *ctxdriver.Table, state request.TableRequest) request.TableRequest {
			state.Search = "mutated"
			return state
		})

	applyTableRequestLifecycle(ctx, definition, "events")

	if !loadCalled {
		t.Fatal("persisted state should be loaded to avoid redundant saves")
	}
	if saved.Search != "mutated" || ctx.TableRequest.Search != "mutated" {
		t.Fatalf("final mutated state was not saved: %#v", saved)
	}
	if len(saved.Sort) != 1 || saved.Sort[0].Column != "DateStart" {
		t.Fatalf("explicit sort was not retained: %#v", saved.Sort)
	}
}

func TestApplyTableRequestLifecycleDoesNotSaveUnchangedExplicitState(t *testing.T) {
	req := httptest.NewRequest("GET", "/table/data?feid=events&search=current&hidden_cols=", nil)
	ctx := ctxdriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	current := request.NormalizeTableRequest(request.TableRequest{Page: 1, PerPage: 10, Search: "current", HiddenColumnsSet: true})
	saveCalled := false

	definition := New[struct{}](nil).
		Persist().
		LoadTableStateUsing(func(_ *ctxdriver.Table, _ string) (*request.TableRequest, error) {
			return &current, nil
		}).
		SaveTableStateUsing(func(_ *ctxdriver.Table, _ string, _ request.TableRequest) error {
			saveCalled = true
			return nil
		})

	applyTableRequestLifecycle(ctx, definition, "events")

	if saveCalled {
		t.Fatal("unchanged table state should not be saved during a passive refresh")
	}
}

// A live refresh asks again for what the table shows, and sends that state
// along. The app's store has nothing to add to it, and every viewer of a live
// table would read it on every refresh. Asking for the matching records of a
// "Select all" sends what the table shows too, even when that is no search and
// no filter: the stored ones would select other records.
func TestApplyTableRequestLifecycleLeavesTheStoreAloneWhenTheTableStaysAsItIs(t *testing.T) {
	calls := ""
	definition := New[struct{}](nil).
		Persist().
		LoadTableStateUsing(func(_ *ctxdriver.Table, _ string) (*request.TableRequest, error) {
			calls += "load "
			return &request.TableRequest{Page: 1, PerPage: 10, Search: "stored"}, nil
		}).
		SaveTableStateUsing(func(_ *ctxdriver.Table, _ string, _ request.TableRequest) error {
			calls += "save "
			return nil
		})
	for _, c := range []struct{ url, calls, search string }{
		{"/events", "load ", "stored"},
		{"/events/table/data?feid=events&per_page=10&search=ada", "load save ", "ada"},
		{"/events/table/row?feid=events&per_page=10&search=ada&page=2", "load save ", "ada"},
		{"/events/table/row?feid=events&per_page=10&search=ada&live_refresh=true", "", "ada"},
		{"/events/table/selection?feid=events&per_page=10&search=ada", "", "ada"},
		{"/events/table/selection?feid=events", "", ""},
	} {
		calls = ""
		ctx := ctxdriver.NewColumnContext(httptest.NewRequest("GET", c.url, nil), httptest.NewRecorder(), request.TableRequest{})
		applyTableRequestLifecycle(ctx, definition, "events")
		if calls != c.calls || ctx.TableRequest.Search != c.search {
			t.Errorf("%s: hooks %q and search %q, want %q and %q", c.url, calls, ctx.TableRequest.Search, c.calls, c.search)
		}
	}
}

// The store was given a filter on today that its user never touched as the day
// it was, so the table went on opening on that day.
func TestTheStoredStateLeavesAFilterAtItsDefaultToTheTable(t *testing.T) {
	today, shown, saves := "2026-06-15", "", 0
	var stored *request.TableRequest
	definition := New[tableDriverContextModel](nil).
		ID("visits").
		Persist().
		Filters(filters.NewTime[tableDriverContextModel]("Day").DefaultValueFn(func(*ctxdriver.Column) (string, error) {
			return today, nil
		})).
		LoadTableStateUsing(func(*ctxdriver.Table, string) (*request.TableRequest, error) { return stored, nil }).
		SaveTableStateUsing(func(_ *ctxdriver.Table, _ string, state request.TableRequest) error {
			stored = &state
			saves++
			return nil
		}).
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[tableDriverContextModel], error) {
			shown, _ = ctx.TableRequest.FilterValue("Day")
			return tableDriverContextTestDriver{}, nil
		})
	visits := NewTableResolvable("/visits", definition)
	expect := func(step, url, day string, wantSaves int) {
		t.Helper()
		shown = ""
		_ = visits.ResolveRaw(httptest.NewRecorder(), httptest.NewRequest("GET", url, nil))
		if shown != day || saves != wantSaves || stored.Search != "ada" {
			t.Errorf("%s: shows the day %q after %d saves, want %q after %d; the stored search is %q",
				step, shown, saves, day, wantSaves, stored.Search)
		}
	}

	search := "/visits/table/data?visits_search=ada&visits_filter%5BDay%5D="
	expect("a search", search+"2026-06-15", "2026-06-15", 1)
	expect("the same again", search+"2026-06-15", "2026-06-15", 1)
	today = "2026-06-16"
	expect("the next day", "/visits", "2026-06-16", 1)

	expect("a day the user chose", search+"2026-06-10", "2026-06-10", 2)
	today = "2026-06-17"
	expect("that day, a day later", "/visits", "2026-06-10", 2)
}

func TestApplyTableRequestLifecycleLimitsSortsWhenMultiSortIsDisabled(t *testing.T) {
	req := httptest.NewRequest("GET", "/table/data?feid=events&sort%5BName%5D=asc&sort%5BStatus%5D=desc&sort_order=Status%2CName", nil)
	ctx := ctxdriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	definition := New[struct{}](nil).ID("events").MultiSort(false)

	applyTableRequestLifecycle(ctx, definition, "events")

	if len(ctx.TableRequest.Sort) != 1 {
		t.Fatalf("expected one sort, got %#v", ctx.TableRequest.Sort)
	}
	if got, want := ctx.TableRequest.Sort[0].Column, "Status"; got != want {
		t.Fatalf("expected the highest-priority sort %q, got %q", want, got)
	}
}

func TestApplyTableRequestLifecycleLimitsCallbackSortsWhenMultiSortIsDisabled(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(
		httptest.NewRequest("GET", "/table/data", nil),
		httptest.NewRecorder(),
		request.TableRequest{},
	)
	definition := New[struct{}](nil).
		MultiSort(false).
		OnTableRequest(func(_ *ctxdriver.Table, state request.TableRequest) request.TableRequest {
			state.Sort = []request.TableSort{
				{Column: "Name", Direction: enum.SortDirectionAscending},
				{Column: "Status", Direction: enum.SortDirectionDescending},
			}
			return state
		})

	applyTableRequestLifecycle(ctx, definition, "events")

	if len(ctx.TableRequest.Sort) != 1 || ctx.TableRequest.Sort[0].Column != "Name" {
		t.Fatalf("expected the callback's first sort to be retained, got %#v", ctx.TableRequest.Sort)
	}
}

func TestPersistWithoutHooksUsesClientPersistence(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(
		httptest.NewRequest("GET", "/operators", nil),
		httptest.NewRecorder(),
		request.TableRequest{},
	)
	definition := New[struct{}](nil).ID("events").Persist()

	if !usesClientTablePersistence(definition, ctx) {
		t.Fatal("Persist without server hooks should use localStorage")
	}
}

func TestPersistFnControlsClientPersistence(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(
		httptest.NewRequest("GET", "/operators", nil),
		httptest.NewRecorder(),
		request.TableRequest{},
	)

	for _, tt := range []struct {
		name    string
		persist bool
	}{
		{name: "enabled", persist: true},
		{name: "disabled", persist: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			definition := New[struct{}](nil).
				ID("events").
				PersistFn(func(_ *ctxdriver.Table) (bool, error) { return tt.persist, nil })

			if got := usesClientTablePersistence(definition, ctx); got != tt.persist {
				t.Fatalf("expected client persistence to be %t, got %t", tt.persist, got)
			}
		})
	}
}

func TestPersistenceHooksDisableClientPersistence(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(
		httptest.NewRequest("GET", "/operators", nil),
		httptest.NewRecorder(),
		request.TableRequest{},
	)
	definition := New[struct{}](nil).
		ID("events").
		Persist().
		SaveTableStateUsing(func(_ *ctxdriver.Table, _ string, _ request.TableRequest) error { return nil })

	if usesClientTablePersistence(definition, ctx) {
		t.Fatal("server persistence hooks should disable localStorage persistence")
	}
}

// A table whose stored state can't be loaded or saved still renders, and the
// failure was only logged: the app's ErrorReporter gets both.
func TestAFailedStateStoreIsReported(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }

	loading, saving := errors.New("load refused"), errors.New("save refused")
	definition := New[struct{}](nil).
		Persist().
		LoadTableStateUsing(func(*ctxdriver.Table, string) (*request.TableRequest, error) { return nil, loading }).
		SaveTableStateUsing(func(*ctxdriver.Table, string, request.TableRequest) error { return saving })
	req := httptest.NewRequest("GET", "/table/data?feid=events&search=incoming", nil)
	ctx := ctxdriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	applyTableRequestLifecycle(ctx, definition, "events")

	if ctx.TableRequest.Search != "incoming" {
		t.Errorf("the table's state is %+v, want what was asked for", ctx.TableRequest)
	}
	if len(reported) != 2 || !errors.Is(reported[0], loading) || !errors.Is(reported[1], saving) {
		t.Errorf("reported %v, want both failures", reported)
	}
}
