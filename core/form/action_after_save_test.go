package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type bookingModel struct {
	ID   uint
	Slot string
}

type bookingForm = form.FormDefinitionResolvable[bookingModel]

// A rule that checks the store ("that slot is already booked") passes before
// the save and fails after it, because the new record now holds the slot.
// Every read of the form after the save used to run the rules again: a
// successful create answered 422 with that error (no success message, no
// reload), and a hook reading the form model after the save failed with a 500.
func TestSuccessfulSaveIsNotReportedAsAValidationFailure(t *testing.T) {
	for name, configure := range map[string]func(*bookingForm){
		"default save": func(*bookingForm) {},
		"after action reads the form model": func(definition *bookingForm) {
			definition.AfterAction(func(ctx *ctxform.FormSubmit[bookingModel]) error {
				_, err := ctx.FormModel()
				return err
			})
		},
		"action reads the form model after saving": func(definition *bookingForm) {
			definition.Action(func(ctx *ctxform.FormSubmit[bookingModel]) error {
				if _, err := ctx.Save(); err != nil {
					return err
				}
				_, err := ctx.FormModel()
				return err
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[bookingModel]()
			viewdefaults.RegisterDefaultViews()

			rows := []bookingModel{}
			slotFree := &rules.Rule{ValidationCallback: func(_ ctxrules.ICtxRule, value []string) error {
				for _, row := range rows {
					if len(value) > 0 && row.Slot == value[0] {
						return errors.New("That slot is already booked.")
					}
				}
				return nil
			}}
			definition := form.New[bookingModel](slicedriver.New(&rows, nil)).
				ID("booking").
				Operation("create").
				Schema(fields.NewInput[bookingModel]("Slot").Rules(slotFree))
			configure(definition)
			resolvable := form.NewFormResolvable("bookings", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/bookings/form", nil))
			request := statefulFormRequest[bookingModel](t, http.MethodPost, "/bookings/form/action?feid=booking", checkpoint, cookies, "",
				url.Values{"Slot": {"9am"}}, []string{"Slot"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/bookings/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if len(rows) != 1 || rows[0].Slot != "9am" {
				t.Fatalf("expected one booking to be created, got %+v", rows)
			}
			if response.Code != http.StatusOK || response.Header().Get("X-Iridium-Validation") != "" {
				t.Fatalf("the saved booking was answered as a failure: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			if location := response.Header().Get("HX-Location"); !strings.Contains(location, "/bookings/create") {
				t.Fatalf("expected the default reload after a successful save, got HX-Location %q", location)
			}
		})
	}
}

type taskModel struct {
	ID     uint
	Title  string
	Status string
}

func (m taskModel) GetID() string { return strconv.FormatUint(uint64(m.ID), 10) }

// A hook that wrote a value and then read the model left the page showing the
// form from before it: a task saved as done was shown as open. The form shown is
// the one the hook left.
func TestAFormShowsWhatAHookWroteBeforeItReadTheModel(t *testing.T) {
	type submit = ctxform.FormSubmit[taskModel]
	write := func(ctx *submit) error { return ctx.SetStateValue("Status", formstate.Present("done")) }
	read := func(ctx *submit) error {
		_, err := ctx.FormModel()
		return err
	}
	save := func(ctx *submit) error {
		_, err := ctx.Save()
		return err
	}
	inOrder := func(steps ...func(*submit) error) func(*submit) error {
		return func(ctx *submit) error {
			for _, step := range steps {
				if err := step(ctx); err != nil {
					return err
				}
			}
			return nil
		}
	}
	for name, test := range map[string]struct {
		configure func(*form.FormDefinitionResolvable[taskModel])
		first     string // the status the form shows before the submit
		stored    string
	}{
		"an action": {func(d *form.FormDefinitionResolvable[taskModel]) {
			d.Action(inOrder(write, read))
		}, "open", "open"},
		"an action that saves in between": {func(d *form.FormDefinitionResolvable[taskModel]) {
			d.Action(inOrder(write, save, read))
		}, "open", "done"},
		"an action that stops": {func(d *form.FormDefinitionResolvable[taskModel]) {
			d.Action(inOrder(write, read, func(ctx *submit) error { return ctx.Halt("Not today") }))
		}, "open", "open"},
		"after the action": {func(d *form.FormDefinitionResolvable[taskModel]) {
			d.AfterAction(inOrder(write, read))
		}, "open", "open"},
		"after the fill": {func(d *form.FormDefinitionResolvable[taskModel]) {
			d.AfterFill(inOrder(write, read))
		}, "done", "done"},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[taskModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []taskModel{{ID: 1, Title: "Paint", Status: "open"}}
			definition := form.New[taskModel](slicedriver.New(&rows, nil)).ID("task").Operation("edit").
				RerenderAfterSubmit().
				SchemaColumnsFixed(3).
				Schema(fields.NewInput[taskModel]("Title").ColumnSpanFull(), fields.NewInput[taskModel]("Status"))
			test.configure(definition)
			resolvable := form.NewFormResolvable("tasks/{id}", definition)
			shows := func(when string, concrete *form.FormConcrete, status string) {
				t.Helper()
				if got := concrete.FieldsArr[1].GetValue(); !slices.Equal(got, []string{status}) {
					t.Errorf("%s, the form shows the status %q, want %q", when, got, status)
				}
				if span := concrete.FieldsArr[0].GetColumnSpan()["lg"]; span != 3 {
					t.Errorf("%s, the full-width title spans %d columns, want 3", when, span)
				}
			}
			initial := httptest.NewRequest(http.MethodGet, "/tasks/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			shows("before the submit", checkpoint, test.first)

			request := statefulFormRequest[taskModel](t, http.MethodPost, "/tasks/1/form/action?feid=task", checkpoint, cookies, "",
				url.Values{"Title": {"Paint the wall"}}, []string{"Title"}, nil)
			request.SetPathValue("id", "1")
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/tasks/1/edit")
			concrete, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[taskModel], *form.FormConcrete, *ctxform.FormSubmit[taskModel]](
				httptest.NewRecorder(), request, resolvers.FormResolverAction, resolvable,
			)
			if err != nil {
				t.Fatal(err)
			}
			shows("after the submit", concrete, "done")
			if rows[0].Status != test.stored {
				t.Errorf("the task is stored as %q, want %q", rows[0].Status, test.stored)
			}
		})
	}
}
