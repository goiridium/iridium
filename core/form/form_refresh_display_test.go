package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// The refresh route (a live update for another component, or the page
// catching up after its event stream was down) rendered the fields' raw
// form state instead of what a picker shows and sends back: a date and time
// as "…09:05:56-04:00", and a date-only field's kept instant with its time of
// day, which the picker then sent back as a new date, so the next save
// stored midnight. It renders the display values, as the other routes do.
func TestRefreshedFormRendersAndSavesDatesAsTheFirstRender(t *testing.T) {
	stored := time.Date(2026, 9, 22, 13, 5, 56, 0, time.UTC)
	for _, zone := range []string{"UTC", "America/Toronto"} {
		t.Run(zone, func(t *testing.T) {
			pinAppZone(t, zone)
			for name, store := range scheduleStores(t, scheduleModel{Opens: stored, Day: stored}) {
				t.Run(name, func(t *testing.T) {
					appZone := config.Config.TimeZone
					configureStatefulForms(t)
					config.Config.TimeZone = appZone
					batch.RegisterUserType[scheduleModel]()
					viewdefaults.RegisterDefaultViews()
					definition := form.NewForm[scheduleModel](store.driver).FEID("schedule").Operation("edit").Schema(
						components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime(),
						components.NewTimeResolvable[scheduleModel, time.Time]("Day"),
					)
					resolvable := form.NewFormResolvable("schedule/{id}", definition)
					mux := http.NewServeMux()
					form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
					initial := httptest.NewRequest(http.MethodGet, "/schedule/1/form", nil)
					initial.SetPathValue("id", "1")
					checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
					first := shownValues(checkpoint)

					// The refresh posts every control as it is.
					request := statefulFormRequest[scheduleModel](t, http.MethodPost, "/schedule/1/form?feid=schedule", checkpoint, cookies, "",
						url.Values{"Opens": {first["Opens"]}, "Day": {first["Day"]}}, nil, nil)
					request.SetPathValue("id", "1")
					request.Header.Set("HX-Request", "true")
					refreshed, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[scheduleModel], *form.FormConcrete, *ctxForm.FormSubmit[scheduleModel]](
						httptest.NewRecorder(), request, resolvers.FormResolverRefresh, resolvable)
					if err != nil {
						t.Fatalf("refresh: %v", err)
					}
					again := shownValues(refreshed)
					if again["Opens"] != first["Opens"] || again["Day"] != first["Day"] {
						t.Fatalf("the refresh renders Opens %q, Day %q; the first render showed %q, %q", again["Opens"], again["Day"], first["Opens"], first["Day"])
					}

					// A save from the refreshed form, sending the pickers as
					// rendered, keeps both stored times.
					save := statefulFormRequest[scheduleModel](t, http.MethodPost, "/schedule/1/form/action?feid=schedule", refreshed, cookies, "",
						url.Values{"Opens": {again["Opens"]}, "Day": {again["Day"]}}, nil, nil)
					save.Header.Set("HX-Request", "true")
					save.Header.Set("HX-Current-URL", "/schedule/1/edit")
					response := httptest.NewRecorder()
					mux.ServeHTTP(response, save)
					saved := store.read()
					if response.Code != http.StatusOK || !saved.Opens.Equal(stored) || !saved.Day.Equal(stored) {
						t.Fatalf("save after the refresh: status %d, stored Opens %v, Day %v; want both %v", response.Code, saved.Opens, saved.Day, stored)
					}
				})
			}
		})
	}
}

func shownValues(c *form.FormConcrete) map[string]string {
	shown := map[string]string{}
	for _, f := range c.FieldsArr {
		if value := f.GetValue(); len(value) > 0 {
			shown[f.GetFormName()] = value[0]
		}
	}
	return shown
}
