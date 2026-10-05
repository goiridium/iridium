package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/network/wrapper"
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
			definition.AfterAction(func(ctx *ctxForm.FormSubmit[bookingModel]) error {
				_, err := ctx.FormModel()
				return err
			})
		},
		"action reads the form model after saving": func(definition *bookingForm) {
			definition.Action(func(ctx *ctxForm.FormSubmit[bookingModel]) error {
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
			slotFree := &rules.Rule{ValidationCallback: func(_ ctxRules.ICtxRule, value []string) error {
				for _, row := range rows {
					if len(value) > 0 && row.Slot == value[0] {
						return errors.New("That slot is already booked.")
					}
				}
				return nil
			}}
			definition := form.NewForm[bookingModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("booking").
				Operation("create").
				Schema(components.NewInputResolvable[bookingModel, string]("Slot").Rules(slotFree))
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
