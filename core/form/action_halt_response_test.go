package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type haltEditModel struct {
	ID   uint
	Name string
}

// A rejected action keeps its submitted draft and never redirects as a success.
// An after-action halt reports failure without undoing a completed save.
func TestReturnedActionHaltKeepsDraftAndDoesNotReportSuccess(t *testing.T) {
	for _, stage := range []string{"before action", "action", "after action", "ordinary error"} {
		t.Run(stage, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[haltEditModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []haltEditModel{{ID: 1, Name: "stored name"}}
			definition := form.NewForm[haltEditModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("halt-edit").Operation("edit").
				Schema(components.NewInputResolvable[haltEditModel, string]("Name"))
			halt := func(ctx *ctxForm.FormSubmit[haltEditModel]) error {
				return ctx.Halt("Reopen this record before editing")
			}
			switch stage {
			case "before action":
				definition.BeforeAction(halt)
			case "action":
				definition.Action(halt)
			case "after action":
				definition.AfterAction(halt)
			case "ordinary error":
				definition.Action(func(*ctxForm.FormSubmit[haltEditModel]) error { return errors.New("store unavailable") })
			}
			resolvable := form.NewFormResolvable("halt-edit/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/halt-edit/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			request := statefulFormRequest[haltEditModel](t, http.MethodPost, "/halt-edit/1/form/action?feid=halt-edit", checkpoint, cookies, "",
				url.Values{"Name": {"unsaved draft"}}, []string{"Name"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/halt-edit/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			wantName := "stored name"
			if stage == "after action" {
				wantName = "unsaved draft"
			}
			if rows[0].Name != wantName {
				t.Fatalf("stored name %q, want %q", rows[0].Name, wantName)
			}
			if stage == "ordinary error" {
				if response.Code != http.StatusInternalServerError || response.Header().Get("X-Iridium-Validation") != "" {
					t.Fatalf("ordinary error changed status: %d", response.Code)
				}
				if response.Header().Get("X-Iridium-Halt") != "" {
					t.Fatal("an ordinary error is marked as halted")
				}
				return
			}
			if response.Code != http.StatusUnprocessableEntity || response.Header().Get("X-Iridium-Validation") != "true" {
				t.Fatalf("halt response: %d %s", response.Code, firstBodyLine(response.Body.String()))
			}
			// The client needs the validation header to swap the form back in;
			// the halt header tells a halt from a validation failure.
			if response.Header().Get("X-Iridium-Halt") != "true" {
				t.Fatal("a halted action answers exactly like a validation failure")
			}
			if response.Header().Get("HX-Location") != "" || response.Header().Get("HX-Redirect") != "" {
				t.Fatal("halted action navigated as a successful save")
			}
			if !strings.Contains(response.Body.String(), "unsaved draft") || !strings.Contains(response.Body.String(), form.StateFieldName) {
				t.Fatal("halted action lost the submitted draft or authenticated checkpoint")
			}
		})
	}
}

// A validation failure answers 422 with X-Iridium-Validation, as a halt does,
// but isn't marked as halted.
func TestValidationFailureIsNotMarkedAsHalted(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[haltEditModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []haltEditModel{{ID: 1, Name: "stored name"}}
	definition := form.NewForm[haltEditModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("halt-validation").Operation("edit").
		Schema(components.NewInputResolvable[haltEditModel, string]("Name").Required())
	resolvable := form.NewFormResolvable("halt-validation/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/halt-validation/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	request := statefulFormRequest[haltEditModel](t, http.MethodPost, "/halt-validation/1/form/action?feid=halt-validation", checkpoint, cookies, "",
		url.Values{"Name": {""}}, []string{"Name"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/halt-validation/1/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity || response.Header().Get("X-Iridium-Validation") != "true" {
		t.Fatalf("validation failure: %d %s", response.Code, firstBodyLine(response.Body.String()))
	}
	if response.Header().Get("X-Iridium-Halt") != "" {
		t.Fatal("a validation failure is marked as halted")
	}
	if rows[0].Name != "stored name" {
		t.Fatalf("a failed validation saved %q", rows[0].Name)
	}
}
