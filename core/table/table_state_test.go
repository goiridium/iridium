package table

import (
	"net/http/httptest"
	"testing"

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

func TestPersistWithoutHooksUsesClientPersistence(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(
		httptest.NewRequest("GET", "/operators", nil),
		httptest.NewRecorder(),
		request.TableRequest{},
	)
	definition := NewTable[struct{}](nil).FEId("events").Persist()

	if !usesClientTablePersistence(definition, ctx) {
		t.Fatal("Persist without server hooks should use localStorage")
	}
}

func TestPersistFnControlsClientPersistence(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(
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
			definition := NewTable[struct{}](nil).
				FEId("events").
				PersistFn(func(_ *ctxDriver.Column) bool { return tt.persist })

			if got := usesClientTablePersistence(definition, ctx); got != tt.persist {
				t.Fatalf("expected client persistence to be %t, got %t", tt.persist, got)
			}
		})
	}
}

func TestPersistenceHooksDisableClientPersistence(t *testing.T) {
	ctx := ctxDriver.NewColumnContext(
		httptest.NewRequest("GET", "/operators", nil),
		httptest.NewRecorder(),
		request.TableRequest{},
	)
	definition := NewTable[struct{}](nil).
		FEId("events").
		Persist().
		SaveTableStateUsing(func(_ *ctxDriver.Column, _ string, _ request.TableRequest) error { return nil })

	if usesClientTablePersistence(definition, ctx) {
		t.Fatal("server persistence hooks should disable localStorage persistence")
	}
}
