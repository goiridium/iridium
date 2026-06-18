package table

import (
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"
)

func TestApplyTableRequestLifecycleLoadsThenMutatesPersistedState(t *testing.T) {
	req := httptest.NewRequest("GET", "/operators", nil)
	ctx := ctxDriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	loaded := request.TableRequest{Page: 3, PerPage: 25, Search: "saved"}
	saveCalled := false

	definition := NewTable[struct{}](nil).
		FEId("events").
		Persist().
		LoadTableStateUsing(func(_ *ctxDriver.Column, feId string) (*request.TableRequest, error) {
			if feId != "events" {
				t.Fatalf("unexpected FEId %q", feId)
			}
			return &loaded, nil
		}).
		SaveTableStateUsing(func(_ *ctxDriver.Column, _ string, _ request.TableRequest) error {
			saveCalled = true
			return nil
		}).
		OnTableRequest(func(_ *ctxDriver.Column, state request.TableRequest) request.TableRequest {
			if state.Search != "saved" {
				t.Fatalf("hook received search %q before persisted state", state.Search)
			}
			state.Sort = []request.TableSort{{Column: "DateStart", Direction: enum.SORTASCENDING}}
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
	ctx := ctxDriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	loadCalled := false
	var saved request.TableRequest

	definition := NewTable[struct{}](nil).
		Persist().
		LoadTableStateUsing(func(_ *ctxDriver.Column, _ string) (*request.TableRequest, error) {
			loadCalled = true
			return &request.TableRequest{Page: 1, PerPage: 10, Search: "persisted"}, nil
		}).
		SaveTableStateUsing(func(_ *ctxDriver.Column, feId string, state request.TableRequest) error {
			if feId != "events" {
				t.Fatalf("unexpected FEId %q", feId)
			}
			saved = state
			return nil
		}).
		OnTableRequest(func(_ *ctxDriver.Column, state request.TableRequest) request.TableRequest {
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
	ctx := ctxDriver.NewColumnContext(req, httptest.NewRecorder(), request.TableRequest{})
	current := request.NormalizeTableRequest(request.TableRequest{Page: 1, PerPage: 10, Search: "current", HiddenColumnsSet: true})
	saveCalled := false

	definition := NewTable[struct{}](nil).
		Persist().
		LoadTableStateUsing(func(_ *ctxDriver.Column, _ string) (*request.TableRequest, error) {
			return &current, nil
		}).
		SaveTableStateUsing(func(_ *ctxDriver.Column, _ string, _ request.TableRequest) error {
			saveCalled = true
			return nil
		})

	applyTableRequestLifecycle(ctx, definition, "events")

	if saveCalled {
		t.Fatal("unchanged table state should not be saved during a passive refresh")
	}
}

func TestDefaultTableStateSessionRoundTrip(t *testing.T) {
	previousStore := auth.Store
	auth.Store = sessions.NewCookieStore([]byte("01234567890123456789012345678901"))
	t.Cleanup(func() { auth.Store = previousStore })

	saveRequest := httptest.NewRequest("GET", "/table/data", nil)
	saveResponse := httptest.NewRecorder()
	saveCtx := ctxDriver.NewColumnContext(saveRequest, saveResponse, request.TableRequest{})
	want := request.TableRequest{
		Page:    2,
		PerPage: 25,
		Search:  "broadcast",
		Filters: []request.TableFilter{{Name: "Status", Value: "on_air"}},
	}
	if err := saveTableStateToSession(saveCtx, "events", want); err != nil {
		t.Fatalf("save table state: %v", err)
	}

	loadRequest := httptest.NewRequest("GET", "/operators", nil)
	for _, cookie := range saveResponse.Result().Cookies() {
		loadRequest.AddCookie(cookie)
	}
	loadCtx := ctxDriver.NewColumnContext(loadRequest, httptest.NewRecorder(), request.TableRequest{})
	got, err := loadTableStateFromSession(loadCtx, "events")
	if err != nil {
		t.Fatalf("load table state: %v", err)
	}
	if got == nil || got.Page != want.Page || got.Search != want.Search || len(got.Filters) != 1 {
		t.Fatalf("unexpected restored state: %#v", got)
	}
}

func TestPersistLifecycleRestoresStateOnLaterPageVisit(t *testing.T) {
	previousStore := auth.Store
	auth.Store = sessions.NewCookieStore([]byte("01234567890123456789012345678901"))
	t.Cleanup(func() { auth.Store = previousStore })
	definition := NewTable[struct{}](nil).FEId("events").Persist()

	filterRequest := httptest.NewRequest("GET", "/table/data?feid=events&filter%5BStatus%5D=on_air&hidden_cols=", nil)
	filterResponse := httptest.NewRecorder()
	filterCtx := ctxDriver.NewColumnContext(filterRequest, filterResponse, request.TableRequest{})
	applyTableRequestLifecycle(filterCtx, definition, "events")

	returnRequest := httptest.NewRequest("GET", "/operators", nil)
	for _, cookie := range filterResponse.Result().Cookies() {
		returnRequest.AddCookie(cookie)
	}
	returnCtx := ctxDriver.NewColumnContext(returnRequest, httptest.NewRecorder(), request.TableRequest{})
	applyTableRequestLifecycle(returnCtx, definition, "events")

	if len(returnCtx.TableRequest.Filters) != 1 || returnCtx.TableRequest.Filters[0].Name != "Status" || returnCtx.TableRequest.Filters[0].Value != "on_air" {
		t.Fatalf("persisted filter was not restored on the later visit: %#v", returnCtx.TableRequest.Filters)
	}
}
