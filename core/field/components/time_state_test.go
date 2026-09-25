package components_test

import (
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/formstate"
)

type timeStateModel struct {
	ID        uint
	StartTime time.Time
}

// pinServerZone sets the application's zone (time.Local when unset) for one
// test, so a result never depends on the machine running it.
func pinServerZone(t *testing.T, name string) {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	original := config.Config.TimeZone
	config.Config.TimeZone = location
	t.Cleanup(func() { config.Config.TimeZone = original })
}

func runTimeLifecycle(t *testing.T, definition *form.FormDefinitionResolvable[timeStateModel], values url.Values) *form.FormLifecycleManager[timeStateModel] {
	t.Helper()
	ctx := ctxForm.NewFormSubmitContext[timeStateModel](
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
		&timeStateModel{},
		enum.FormOperationCreate,
		nil,
	)
	state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
	draft := make(map[string]formstate.Value, len(values))
	for path, items := range values {
		draft[path] = formstate.PresentValues(items)
	}
	if err := state.Replace(draft); err != nil {
		t.Fatal(err)
	}
	ctx.SetState(state)
	return form.NewFormLifecycleManager(definition.Resolve(ctx), ctx, options.NewIgnoreAllFieldValidation(), state)
}

// saveAndReload submits a browser value, then renders the saved model the way
// an edit form loads it. It returns the saved time and the reloaded display.
func saveAndReload(t *testing.T, field *components.TimeResolvable[timeStateModel, time.Time], browserValue string) (time.Time, string) {
	t.Helper()
	batch.RegisterUserType[timeStateModel]()
	var saved time.Time
	definition := form.NewForm[timeStateModel](nil).
		Schema(field).
		Action(func(ctx *ctxForm.FormSubmit[timeStateModel]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			saved = model.StartTime
			return nil
		})

	if _, err := runTimeLifecycle(t, definition, url.Values{"StartTime": {browserValue}}).RunActionLifecycle(); err != nil {
		t.Fatal(err)
	}

	encoded, err := form.ParseTypeToValues(&timeStateModel{StartTime: saved})
	if err != nil {
		t.Fatal(err)
	}
	result, err := runTimeLifecycle(t, definition, url.Values{"StartTime": encoded["StartTime"]}).RunLoadLifecycle()
	if err != nil {
		t.Fatal(err)
	}
	return saved, result.FieldsMap["StartTime"].GetValue()[0]
}

func TestTimeOnlyValuesKeepTheirClockThroughSaveAndReload(t *testing.T) {
	cases := []struct {
		name     string
		server   string
		timezone string
	}{
		{name: "picker zone on a UTC server", server: "UTC", timezone: "America/Toronto"},
		{name: "no picker zone on a Toronto server", server: "America/Toronto"},
		{name: "picker zone east of UTC", server: "UTC", timezone: "Asia/Kolkata"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pinServerZone(t, tc.server)
			field := components.NewTimeResolvable[timeStateModel, time.Time]("StartTime").
				ShowTime().
				ShowSeconds().
				HideCalendar()
			if tc.timezone != "" {
				field.Timezone(tc.timezone)
			}

			saved, display := saveAndReload(t, field, "0001-01-01T10:45:30.000")
			if saved.Hour() != 10 || saved.Minute() != 45 || saved.Second() != 30 {
				t.Fatalf("expected the saved clock 10:45:30, got %s", saved.Format("15:04:05"))
			}
			if display != "0001-01-01T10:45:30.000" {
				t.Fatalf("expected the reloaded clock 10:45:30, got %q", display)
			}
		})
	}
}
