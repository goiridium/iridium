package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
)

type lockedRowItem struct {
	ID   uint
	Code string
}

type lockedRowsModel struct {
	ID    uint
	Name  string
	Items []lockedRowItem
}

// A disabled or read-only field skips its rules (the user could not fix an
// error on it), and a repeater row is saved whole from the draft. A row field
// refused while editable keeps the refused value in the draft; once it is
// disabled or read-only (a DisabledFn reading another field), the next save
// stored that value without its rules.
func TestLockedRepeaterRowFieldDoesNotSaveARefusedDraftValue(t *testing.T) {
	for _, lockWith := range []string{"DisabledFn", "ReadOnlyFn"} {
		t.Run(lockWith, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lockedRowsModel]()
			viewdefaults.RegisterDefaultViews()
			var locked atomic.Bool
			isLocked := func(*ctxForm.Field[lockedRowsModel]) bool { return locked.Load() }
			code := components.NewInputResolvable[lockedRowsModel, string]("Code").MaxLength(3)
			if lockWith == "DisabledFn" {
				code.DisabledFn(isLocked)
			} else {
				code.ReadOnlyFn(isLocked)
			}
			rows := []lockedRowsModel{{ID: 1, Name: "n", Items: []lockedRowItem{{ID: 11, Code: "ok"}}}}
			definition := form.NewForm[lockedRowsModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("locked-row").
				Operation("edit").
				RerenderAfterSubmit().
				Schema(
					components.NewInputResolvable[lockedRowsModel, string]("Name"),
					repeater.NewRepeaterResolvable[lockedRowsModel]("Items").Schema(code),
				)
			resolvable := form.NewFormResolvable("locked-row/{id}", definition)
			initial := httptest.NewRequest(http.MethodGet, "/locked-row/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			send := func(resolver, route string, from *form.FormConcrete, values url.Values, touched []string, header map[string]string) (*form.FormConcrete, int) {
				request := statefulFormRequest[lockedRowsModel](t, http.MethodPost, route, from, cookies, "", values, touched, nil)
				request.SetPathValue("id", "1")
				request.Header.Set("HX-Request", "true")
				request.Header.Set("HX-Current-URL", "/locked-row/1/edit")
				for name, value := range header {
					request.Header.Set(name, value)
				}
				recorder := httptest.NewRecorder()
				concrete, _ := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[lockedRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[lockedRowsModel]](
					recorder, request, resolver, resolvable,
				)
				cookies = keepCookies(cookies, recorder)
				return concrete, recorder.Code
			}

			// Editable, the too-long code is refused, and the draft keeps it.
			refused, status := send(resolvers.FormResolverAction, "/locked-row/1/form/action?feid=locked-row", checkpoint,
				url.Values{"Name": {"n"}, "Items[0].Code": {"TOOLONG"}}, []string{"Items[0].Code"}, nil)
			if refused == nil || refused.StateTokenStr == "" || rows[0].Items[0].Code != "ok" {
				t.Fatalf("submitting TOOLONG while editable: status %d, stored %+v; want it refused", status, rows[0].Items)
			}

			// A live change of Name re-renders the form with Code locked.
			locked.Store(true)
			live, status := send(resolvers.FormResolverLive, "/locked-row/1/form/live?feid=locked-row", refused,
				url.Values{"Name": {"n2"}, "Items[0].Code": {"TOOLONG"}}, []string{"Name"}, map[string]string{"X-Iridium-Field": "Name"})
			if live == nil || live.StateTokenStr == "" {
				t.Fatalf("live change with Code locked: status %d, no form to continue from", status)
			}

			_, status = send(resolvers.FormResolverAction, "/locked-row/1/form/action?feid=locked-row", live,
				url.Values{"Name": {"n2"}}, []string{"Name"}, nil)
			if len(rows[0].Items) > 0 && rows[0].Items[0].Code == "TOOLONG" {
				t.Fatalf("status %d, stored %+v: the locked row field's refused value was saved", status, rows[0])
			}
			if status != http.StatusUnprocessableEntity {
				t.Fatalf("status %d, want 422: the row field's rules refuse the draft value", status)
			}
		})
	}
}
