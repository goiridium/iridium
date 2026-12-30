package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/registry"
)

type visit struct {
	ID    uint
	Day   time.Time
	Until time.Time
	Notes string
}

func (v visit) GetID() string { return strconv.FormatUint(uint64(v.ID), 10) }

// A box that takes typing sends text that isn't a date as it is. The field
// says so, once, and keeps the text until it is corrected: nothing reads it as
// a date, the rest of the form works, and the record keeps its own date.
//
// Another field's callback that read such a date, such as a limit that follows
// it, failed on it, and the whole request with it.
func TestADateTypedWronglyStaysOnItsField(t *testing.T) {
	stored := time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC)
	const plain = "Please enter a valid date and time"
	for name, test := range map[string]struct {
		text    string
		message string
		field   func(*fields.TimeResolvable[visit]) *fields.TimeResolvable[visit]
	}{
		"a day that doesn't exist": {text: "31/02/2026", message: plain},
		"another word":             {text: "next week", message: plain},
		"without the field's rules": {text: "31/02/2026", message: plain, field: func(day *fields.TimeResolvable[visit]) *fields.TimeResolvable[visit] {
			return day.NoImplicitRules()
		}},
		"in the field's own words": {text: "31/02/2026", message: "Which day?", field: func(day *fields.TimeResolvable[visit]) *fields.TimeResolvable[visit] {
			return day.ValidationMessages(map[string]string{"validation.datetime": "Which day?"})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[visit]()
			viewdefaults.RegisterDefaultViews()
			rows := []visit{{ID: 1, Day: stored, Notes: "stored"}}
			var heard, limits []time.Time
			day := fields.NewTime[visit]("Day").AllowInput().Live().
				AfterStateUpdated(func(day time.Time, _ *ctxform.Field[visit]) (time.Time, error) {
					heard = append(heard, day)
					return day, nil
				}).
				MutateStateBeforeValidation(func(day time.Time, _ *ctxform.Field[visit]) (time.Time, error) {
					heard = append(heard, day)
					return day, nil
				})
			if test.field != nil {
				day = test.field(day)
			}
			definition := form.New[visit](slicedriver.New(&rows, nil)).ID("visit").Operation("edit").Schema(
				day,
				fields.NewTime[visit]("Until").MinDateFn(func(ctx *ctxform.Field[visit]) (*time.Time, error) {
					first, err := ctx.GetRawAs[time.Time]("Day")
					if err != nil || first.IsZero() {
						return nil, err
					}
					limits = append(limits, first)
					return &first, nil
				}),
				fields.NewInput[visit]("Notes").Live().
					AfterStateUpdatedAs(func(notes string, _ *ctxform.Field[visit]) (string, error) {
						return notes + "!", nil
					}),
			)
			resolvable := form.NewFormResolvable("visits/{id}", definition)
			initial := httptest.NewRequest(http.MethodGet, "/visits/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			limits = nil

			send := func(resolver, changed string, submitted url.Values) int {
				t.Helper()
				submitted.Set("Until", "")
				request := statefulFormRequest[visit](t, http.MethodPost, "/visits/1/form/live?feid=visit", checkpoint, cookies, "", submitted, []string{changed}, nil)
				request.SetPathValue("id", "1")
				request.Header.Set("HX-Request", "true")
				request.Header.Set("HX-Current-URL", "/visits/1/edit")
				request.Header.Set("X-Iridium-Field", changed)
				response := httptest.NewRecorder()
				concrete, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[visit], *form.FormConcrete, *ctxform.FormSubmit[visit]](
					response, request, resolver, resolvable,
				)
				if err != nil {
					t.Fatalf("a form with the day %q: %v", submitted.Get("Day"), err)
				}
				checkpoint = concrete
				return response.Code
			}
			fieldOf := func(name string) field.IField {
				index := slices.IndexFunc(checkpoint.FieldsArr, func(f field.IField) bool { return f.GetFormName() == name })
				return checkpoint.FieldsArr[index]
			}
			refused := func(request string, code int) {
				t.Helper()
				if got := fieldOf("Day").GetValidationMessages(); code != http.StatusUnprocessableEntity || !slices.Equal(got, []string{test.message}) {
					t.Fatalf("%s answered %d with %q, want %d with only %q", request, code, got, http.StatusUnprocessableEntity, test.message)
				}
				if got := fieldOf("Day").GetValue(); !slices.Equal(got, []string{test.text}) {
					t.Fatalf("%s: the box gets %q back, want %q", request, got, test.text)
				}
				if got := fieldOf("Until").GetValidationMessages(); len(got) != 0 {
					t.Fatalf("%s: the field that reads the day says %q", request, got)
				}
				if len(heard) != 0 || len(limits) != 0 {
					t.Fatalf("%s: the text was read as %v and, for a limit, as %v", request, heard, limits)
				}
			}

			refused("the live request", send(resolvers.FormResolverLive, "Day", url.Values{"Day": {test.text}}))
			refused("another field's", send(resolvers.FormResolverLive, "Notes", url.Values{"Day": {test.text}, "Notes": {"typed"}}))
			if got := fieldOf("Notes").GetValue(); !slices.Equal(got, []string{"typed!"}) {
				t.Fatalf("the notes' own callback left %q, want typed!", got)
			}
			refused("the save", send(resolvers.FormResolverAction, "Day", url.Values{"Day": {test.text}}))
			if rows[0] != (visit{ID: 1, Day: stored, Notes: "stored"}) {
				t.Fatalf("a refused save stored %+v", rows[0])
			}

			if code := send(resolvers.FormResolverAction, "Day", url.Values{"Day": {"2026-02-28T00:00:00.000"}}); code != http.StatusOK {
				t.Fatalf("the save of a corrected day answered %d with %q", code, fieldOf("Day").GetValidationMessages())
			}
			corrected := time.Date(2026, time.February, 28, 0, 0, 0, 0, time.UTC)
			if rows[0] != (visit{ID: 1, Day: corrected, Notes: "typed!"}) {
				t.Fatalf("saved %+v, want the 28th and the notes", rows[0])
			}
		})
	}
}
