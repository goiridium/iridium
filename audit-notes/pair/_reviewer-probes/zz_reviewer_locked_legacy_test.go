package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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

type legacyRowItem struct {
	ID   uint
	Code string
}

type legacyRowsModel struct {
	ID    uint
	Name  string
	Items []legacyRowItem
}

// Reviewer probe (S3-6, feea677b): a row field that is always disabled (or
// read-only) and whose STORED value breaks its rule (legacy data, a rule added
// later). The user only edits Name. Before the fix the save went through;
// does it now refuse the whole record over a field nobody can edit?
func TestReviewerLockedRowFieldWithLegacyStoredValue(t *testing.T) {
	for _, lockWith := range []string{"Disabled", "ReadOnly"} {
		t.Run(lockWith, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[legacyRowsModel]()
			viewdefaults.RegisterDefaultViews()
			code := components.NewInputResolvable[legacyRowsModel, string]("Code").MaxLength(3)
			always := func(*ctxForm.Field[legacyRowsModel]) bool { return true }
			if lockWith == "Disabled" {
				code.DisabledFn(always)
			} else {
				code.ReadOnlyFn(always)
			}
			rows := []legacyRowsModel{{ID: 1, Name: "n", Items: []legacyRowItem{{ID: 11, Code: "LEGACY"}}}}
			definition := form.NewForm[legacyRowsModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("legacy-row").
				Operation("edit").
				RerenderAfterSubmit().
				Schema(
					components.NewInputResolvable[legacyRowsModel, string]("Name"),
					repeater.NewRepeaterResolvable[legacyRowsModel]("Items").Schema(code),
				)
			resolvable := form.NewFormResolvable("legacy-row/{id}", definition)
			initial := httptest.NewRequest(http.MethodGet, "/legacy-row/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			request := statefulFormRequest[legacyRowsModel](t, http.MethodPost, "/legacy-row/1/form/action?feid=legacy-row", checkpoint, cookies, "",
				url.Values{"Name": {"n2"}}, []string{"Name"}, nil)
			request.SetPathValue("id", "1")
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/legacy-row/1/edit")
			recorder := httptest.NewRecorder()
			_, _ = bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[legacyRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[legacyRowsModel]](
				recorder, request, resolvers.FormResolverAction, resolvable,
			)
			body := recorder.Body.String()
			t.Logf("%s: status %d, stored %+v, body mentions 3 characters: %v", lockWith, recorder.Code, rows[0],
				strings.Contains(body, "3"))
			if recorder.Code != http.StatusOK || rows[0].Name != "n2" {
				t.Errorf("editing only Name was refused (status %d, stored %+v) because a %s row field's stored value breaks its rule", recorder.Code, rows[0], lockWith)
			}
		})
	}
}
