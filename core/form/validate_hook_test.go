package form_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type validatedLine struct {
	Label string
}

type validatedOrder struct {
	ID    uint
	Name  string
	Lines []validatedLine
}

// validatedForm serves an edit form over one stored order whose Validate
// hook is validate, and submits values to it.
type validatedForm struct {
	rows  []validatedOrder
	calls int
	seen  validatedOrder
}

func (v *validatedForm) submit(t *testing.T, validate func(ctx *ctxform.FormSubmit[validatedOrder]) error, values url.Values, live bool) *httptest.ResponseRecorder {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[validatedOrder]()
	viewdefaults.RegisterDefaultViews()
	v.rows = []validatedOrder{{ID: 1, Name: "stored", Lines: []validatedLine{{Label: "first"}, {Label: "second"}}}}
	definition := form.New[validatedOrder](slicedriver.New(&v.rows, nil)).
		ID("validated").Operation("edit").
		Schema(
			fields.NewInput[validatedOrder]("Name").Required(),
			repeater.NewRepeater[validatedOrder]("Lines").Schema(fields.NewInput[validatedOrder]("Label")),
		).
		Validate(func(ctx *ctxform.FormSubmit[validatedOrder]) error {
			v.calls++
			if model, err := ctx.FormModel(); err == nil {
				v.seen = *model
			}
			return validate(ctx)
		})
	resolvable := form.NewFormResolvable("validated/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/validated/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	route, touched := "/validated/1/form/action?feid=validated", []string{"Name"}
	if live {
		route = "/validated/1/form/live?feid=validated"
	}
	// A browser submits the rows' inputs too.
	for i, line := range v.rows[0].Lines {
		if key := fmt.Sprintf("Lines[%d].Label", i); values[key] == nil {
			values[key] = []string{line.Label}
		}
	}
	request := statefulFormRequest[validatedOrder](t, http.MethodPost, route, checkpoint, cookies, "", values, touched, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/validated/1/edit")
	if live {
		request.Header.Set("X-Iridium-Field", "Name")
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// failedValidation checks the response is a validation failure that kept the
// stored order.
func (v *validatedForm) failedValidation(t *testing.T, response *httptest.ResponseRecorder, halted bool) {
	t.Helper()
	if response.Code != http.StatusUnprocessableEntity || response.Header().Get("X-Iridium-Validation") != "true" {
		t.Fatalf("status %d, validation header %q: %s", response.Code, response.Header().Get("X-Iridium-Validation"), firstBodyLine(response.Body.String()))
	}
	if got := response.Header().Get("X-Iridium-Halt") == "true"; got != halted {
		t.Errorf("halted %v, want %v", got, halted)
	}
	if v.rows[0].Name != "stored" {
		t.Errorf("a failed validation saved the name %q", v.rows[0].Name)
	}
}

// The hook sees the submitted model, and its messages land on their fields,
// a repeater row's on that row.
func TestValidateHookShowsMessagesOnTheirFields(t *testing.T) {
	var v validatedForm
	response := v.submit(t, func(*ctxform.FormSubmit[validatedOrder]) error {
		return form.FieldErrors{"Name": {"That name is taken."}, "Lines[1].Label": {"The second label is wrong."}}
	}, url.Values{"Name": {"submitted"}}, false)
	v.failedValidation(t, response, false)
	if v.calls != 1 || v.seen.Name != "submitted" || len(v.seen.Lines) != 2 {
		t.Errorf("the hook ran %d times and saw %+v", v.calls, v.seen)
	}

	body := response.Body.String()
	name, first, second := fieldMarkup(body, "Name"), fieldMarkup(body, "Lines[0].Label"), fieldMarkup(body, "Lines[1].Label")
	if !strings.Contains(name, "That name is taken.") {
		t.Errorf("the name field doesn't show its message:\n%s", name)
	}
	if strings.Contains(first, "The second label is wrong.") || !strings.Contains(second, "The second label is wrong.") {
		t.Errorf("the second row's message isn't on the second row:\nfirst row: %s\nsecond row: %s", first, second)
	}
}

// fieldMarkup is the markup from the input named path to the next input of
// the form.
func fieldMarkup(body, path string) string {
	start := strings.Index(body, `name="`+path+`"`)
	if start < 0 {
		return ""
	}
	rest := body[start+1:]
	if end := strings.Index(rest, ` name="`); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// A message whose path names no field is the form's own: the submit halts
// with it.
func TestValidateHookMessagesForNoFieldAreTheForms(t *testing.T) {
	var v validatedForm
	response := v.submit(t, func(*ctxform.FormSubmit[validatedOrder]) error {
		return form.FieldErrors{"Customer": {"The customer is on hold."}}
	}, url.Values{"Name": {"submitted"}}, false)
	v.failedValidation(t, response, true)
}

func TestValidateHookErrorsFailTheSubmit(t *testing.T) {
	var v validatedForm
	wrapped := v.submit(t, func(*ctxform.FormSubmit[validatedOrder]) error {
		return fmt.Errorf("checking the order: %w", form.FieldErrors{"Name": {"That name is taken."}})
	}, url.Values{"Name": {"submitted"}}, false)
	v.failedValidation(t, wrapped, false)

	var other validatedForm
	response := other.submit(t, func(*ctxform.FormSubmit[validatedOrder]) error {
		return errors.New("the rules service is down")
	}, url.Values{"Name": {"submitted"}}, false)
	if response.Code != http.StatusInternalServerError || other.rows[0].Name != "stored" {
		t.Errorf("an error from the hook answered %d and stored %q", response.Code, other.rows[0].Name)
	}
}

func TestValidateHookPassingSaves(t *testing.T) {
	var v validatedForm
	response := v.submit(t, func(*ctxform.FormSubmit[validatedOrder]) error { return nil }, url.Values{"Name": {"submitted"}}, false)
	if response.Code >= 400 || v.rows[0].Name != "submitted" {
		t.Errorf("a passing hook answered %d and stored %q", response.Code, v.rows[0].Name)
	}
}

// The hook runs once the fields pass, on submits only.
func TestValidateHookWaitsForTheFieldsAndTheSubmit(t *testing.T) {
	var invalid validatedForm
	response := invalid.submit(t, func(*ctxform.FormSubmit[validatedOrder]) error { return nil }, url.Values{"Name": {""}}, false)
	invalid.failedValidation(t, response, false)
	if invalid.calls != 0 {
		t.Errorf("the hook ran %d times on a form whose fields failed", invalid.calls)
	}

	var live validatedForm
	live.submit(t, func(*ctxform.FormSubmit[validatedOrder]) error {
		return form.FieldErrors{"Name": {"That name is taken."}}
	}, url.Values{"Name": {"typing"}}, true)
	if live.calls != 0 {
		t.Errorf("the hook ran %d times on a live request", live.calls)
	}
}

func TestFieldErrorsReadAsOneMessage(t *testing.T) {
	errs := form.FieldErrors{}
	errs.Add("Name", "That name is taken.")
	errs.Add("Lines[0].Label", "Too long.")
	errs.Add("Name", "Too short.")
	if got, want := errs.Error(), "Lines[0].Label: Too long.; Name: That name is taken.; Name: Too short."; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
