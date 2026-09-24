package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/form"
)

type recordAccessModel struct {
	ID uint
}

func TestCanAccessStopsAfterAllowedHandler(t *testing.T) {
	page := NewCustomPanelPage("Allowed", "/allowed").
		CanAccess(func(*ctxPanel.PanelPage) bool {
			return true
		})
	if len(page.AuthMiddlewareArr) != 1 {
		t.Fatalf("registered %d access middleware, want 1", len(page.AuthMiddlewareArr))
	}

	handler := page.AuthMiddlewareArr[0](http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/allowed", nil))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; location = %q", response.Code, http.StatusNoContent, response.Header().Get("Location"))
	}
}

func TestCanAccessStoresNavigationLockPredicate(t *testing.T) {
	ctx := ctxPanel.NewPanelPageContext(
		httptest.NewRequest(http.MethodGet, "/allowed", nil),
		httptest.NewRecorder(),
	)

	t.Run("allowed resolves unlocked", func(t *testing.T) {
		page := NewCustomPanelPage("Allowed", "/allowed").
			CanAccess(func(*ctxPanel.PanelPage) bool { return true })
		if page.PanelPageResolvable.ResolveNavElement(ctx).Locked {
			t.Fatal("allowed page must not be locked")
		}
	})

	t.Run("denied resolves locked", func(t *testing.T) {
		page := NewCustomPanelPage("Denied", "/denied").
			CanAccess(func(*ctxPanel.PanelPage) bool { return false })
		if !page.PanelPageResolvable.ResolveNavElement(ctx).Locked {
			t.Fatal("denied page must be locked")
		}
	})

	t.Run("page without CanAccess is never locked", func(t *testing.T) {
		page := NewCustomPanelPage("Open", "/open")
		if page.PanelPageResolvable.ResolveNavElement(ctx).Locked {
			t.Fatal("page without CanAccess must not be locked")
		}
	})
}

func TestRecordCanAccessIsNotEvaluatedWithoutARecord(t *testing.T) {
	called := false
	page := NewPanelFormRecordPage(
		"Edit",
		"/{id}/edit",
		form.NewForm[recordAccessModel](nil),
	).CanAccess(func(ctx *ctxPanel.PanelPageRecord[recordAccessModel]) bool {
		called = true
		return ctx.Model.ID != 0
	})

	if page.ResolveNavElement(navTestCtx()).Locked {
		t.Fatal("record pages without a record must not be treated as denied navigation")
	}
	if called {
		t.Fatal("record access predicate ran while resolving navigation without a record")
	}
}

// A record page's access check answered a missing record (or a failed driver)
// with http.Redirect(..., 500): a server error for what is a 404.
func TestRecordCanAccessOnMissingRecordIsNotFound(t *testing.T) {
	rows := []recordAccessModel{{ID: 1}}
	page := NewPanelFormRecordPage("Edit", "/{id}/edit",
		form.NewForm[recordAccessModel](slicedriver.NewSliceDriver(&rows, nil)),
	).CanAccess(func(*ctxPanel.PanelPageRecord[recordAccessModel]) bool { return true })

	serve := func(id string) (*httptest.ResponseRecorder, bool) {
		reached := false
		handler := page.AuthMiddlewareArr[0](http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
		request := httptest.NewRequest(http.MethodGet, "/"+id+"/edit", nil)
		request.SetPathValue("id", id)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response, reached
	}

	if response, reached := serve("99"); response.Code != http.StatusNotFound || reached {
		t.Fatalf("missing record: status %d, reached page %v; want 404", response.Code, reached)
	}
	if _, reached := serve("1"); !reached {
		t.Fatal("an existing, permitted record must reach the page")
	}
}
