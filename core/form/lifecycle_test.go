package form_test

import (
	"errors"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxForm"
	driver2 "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/rules"
)

type TestForm struct {
	Id        uint
	Name      string
	Age       int
	StartTime time.Time
}

var driver *slicedriver.SliceDriver[TestForm]

func (t TestForm) GetID() uint { return t.Id }

func withoutInternalAsserts(t *testing.T) {
	t.Helper()

	enableInternalAsserts := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = false
	t.Cleanup(func() {
		config.Config.EnableInternalAsserts = enableInternalAsserts
	})
}

func TestRunLoad(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	t.Run("fill model sets the backing model", func(t *testing.T) {
		expected := &TestForm{Name: "Joe", Age: 22}
		ctx := basicEmptyCtx()
		ctx.Model = nil
		definition := GetNewTestForm(driver).
			FillModel(func(ctx *ctxForm.FormSubmit[TestForm]) (*TestForm, error) {
				return expected, nil
			}).
			Resolve(ctx)

		ctx.SetRecordResolver(func() (*TestForm, error) {
			return definition.FormHooksArr.FillModel(ctx)
		})
		if _, err := ctx.Record(); err != nil {
			t.Fatal(err)
		}
		if ctx.Model != expected {
			t.Fatalf("expected FillModel to set the backing model")
		}
	})

	t.Run("driverless form fills without a backing model", func(t *testing.T) {
		ctx := ctxForm.NewFormSubmitContext[TestForm](
			httptest.NewRequest("GET", "/conversions", nil),
			httptest.NewRecorder(),
			nil,
			enum.FormOperationCreate,
			nil,
		)
		data := ctx.FormValues()
		_, err := ctx.Record()
		if err != nil {
			t.Fatal(err)
		}
		if len(data) != 0 {
			t.Fatalf("expected an empty initial form state, got %v", data)
		}
		if ctx.Model != nil {
			t.Fatalf("expected the backing model to remain nil, got %#v", ctx.Model)
		}
	})

	t.Run("record form still requires its backing model", func(t *testing.T) {
		ctx := ctxForm.NewFormSubmitContextWithTargetID[TestForm](
			httptest.NewRequest("GET", "/records/42/edit", nil),
			httptest.NewRecorder(),
			nil,
			enum.FormOperationEdit,
			"42",
			nil,
		)
		if _, err := ctx.Record(); err == nil {
			t.Fatal("expected a missing record model to fail")
		}
	})

	t.Run("FillState initializes the draft without replacing the record", func(t *testing.T) {
		ctx := basicEmptyCtx()
		ctx.Model = nil
		definition := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name"),
				components.NewInputResolvable[TestForm, string]("Age"),
			).
			FillState(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				if err := ctx.SetStateValue("Name", formstate.Present("Joe")); err != nil {
					return err
				}
				return ctx.SetStateValue("Age", formstate.Present("22"))
			}).
			Resolve(ctx)
		manager := newLifecycleManager[TestForm](definition, nil, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if result.FieldsMap["Name"].GetValue()[0] != "Joe" || result.FieldsMap["Age"].GetValue()[0] != "22" {
			t.Fatalf("expected FillState values in the rendered draft")
		}
		if ctx.Model != nil {
			t.Fatalf("expected FillState to leave the persisted record snapshot nil")
		}
	})

	t.Run("test happy path fill cycle", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("name"),
				components.NewInputResolvable[TestForm, string]("age"),
			)

		data := map[string][]string{
			"name": {"Joe"},
			"age":  {"22"},
		}
		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Error(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"name": {Name: "name", Value: []string{"Joe"}, Length: 1},
			"age":  {Name: "age", Value: []string{"22"}, Length: 1},
		})
	})

	t.Run("mutate form data before fill", func(t *testing.T) {
		t.Run("test mutate state before fill", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name"),
					components.NewInputResolvable[TestForm, string]("age"),
				).
				MutateStateBeforeFill(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					return ctx.SetStateValue("name", formstate.Present("Harry"))
				})

			data := map[string][]string{
				"name": {"Joe"},
				"age":  {"22"},
			}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err != nil {
				t.Error(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"Harry"}, Length: 1},
				"age":  {Name: "age", Value: []string{"22"}, Length: 1},
			})
		})

		t.Run("test returns error if mutate state before fill has issue", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name"),
					components.NewInputResolvable[TestForm, string]("age"),
				).
				MutateStateBeforeFill(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					return errors.New("error")
				})

			data := map[string][]string{
				"name": {"Joe"},
				"age":  {"22"},
			}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err == nil {
				t.Error(err)
			}
			if result != nil {
				t.Errorf("Expected nil result, got %v", result)
			}
		})
	})

	t.Run("test MutateStateBeforeFill", func(t *testing.T) {
		t.Run("field mutators receive resolved defaults", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						DefaultValueFn(func(ctx *ctxForm.Field[TestForm]) string {
							return "night owl"
						}).
						MutateStateBeforeFill(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return strings.ReplaceAll(state, " ", "-"), nil
						}),
				)

			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{}, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err != nil {
				t.Fatal(err)
			}
			if got := result.FieldsMap["name"].GetValue(); !arrcmp(got, []string{"night-owl"}) {
				t.Fatalf("expected the field mutator to receive and transform the default, got %v", got)
			}
		})

		t.Run("happy path", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						MutateStateBeforeFill(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return "Harry", nil
						}),
					components.NewInputResolvable[TestForm, string]("age").
						MutateStateBeforeFill(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return state + "-post-fixed", nil
						}),
				)

			data := map[string][]string{
				"name": {"Joe"},
				"age":  {"22"},
			}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err != nil {
				t.Error(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"Harry"}, Length: 1},
				"age":  {Name: "age", Value: []string{"22-post-fixed"}, Length: 1},
			})
		})

		t.Run("test returning multiple values", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, []string]("name").
						MutateStateBeforeFill(func(state []string, ctx *ctxForm.Field[TestForm]) ([]string, error) {
							return []string{"Harry", "Harry"}, nil
						}),
				)
			data := map[string][]string{
				"name": {"Joe"},
			}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err != nil {
				t.Error(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"Harry", "Harry"}, Length: 2},
			})
		})

		t.Run("test returning value and err", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						MutateStateBeforeFill(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return "Harry", errors.New("error")
						}),
				)
			data := map[string][]string{
				"name": {"Joe"},
			}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err == nil {
				t.Error(err)
			}
			if result != nil {
				t.Errorf("Expected nil result, got %v", result)
			}
		})

		t.Run("test nested method", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					layout.NewCardResolvable[TestForm]("card-1").
						Schema(
							layout.NewCardResolvable[TestForm]("card-2").
								Schema(
									layout.NewCardResolvable[TestForm]("card-3").
										Schema(
											layout.NewCardResolvable[TestForm]("card-4").
												Schema(
													components.NewInputResolvable[TestForm, string]("name").
														MutateStateBeforeFill(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
															return "Harry", nil
														}),
												),
										),
								),
						),
				)
			data := map[string][]string{
				"card-1::card-2::card-3::card-4::name": {"Joe"},
			}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err != nil {
				t.Error(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"name":   {Name: "name", Value: []string{"Harry"}, Length: 2},
				"card-1": {Name: "card-1", Value: []string{}, Length: 0},
				"card-2": {Name: "card-2", Value: []string{}, Length: 0},
				"card-3": {Name: "card-3", Value: []string{}, Length: 0},
				"card-4": {Name: "card-4", Value: []string{}, Length: 0},
			})
		})
	})
	t.Run("test after fill", func(t *testing.T) {
		t.Run("happy path", func(t *testing.T) {
			var x = 1
			f := GetNewTestForm(driver).
				Schema().
				AfterFill(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					x += 1
					return nil
				})

			data := map[string][]string{}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err != nil {
				t.Error(err)
			}
			if x != 2 {
				t.Errorf("Expected x to be 2, got %d", x)
			}
			if !result.AllValidationPassed {
				t.Errorf("Expected all fields to be valid")
			}
		})
		t.Run("failure exits", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema().
				AfterFill(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					return errors.New("New error")
				})

			data := map[string][]string{}
			ctx := basicEmptyCtx()
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLoadLifecycle()
			if err == nil {
				t.Error(err)
			}
			if result != nil {
				t.Errorf("Expected all fields to be valid")
			}
		})
	})
}

func TestTimeFieldTimezone(t *testing.T) {
	batch.RegisterUserType[TestForm]()
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("typed callback receives the configured IANA location", func(t *testing.T) {
		var observed time.Time
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().
					Timezone("America/Toronto").
					Live().
					AfterStateUpdated(func(state time.Time, ctx *ctxForm.Field[TestForm]) (time.Time, error) {
						observed = state
						return state, nil
					}),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		data := url.Values{"StartTime": {"2026-07-01T10:30:00.000"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("StartTime")
		if err != nil {
			t.Fatal(err)
		}

		if observed.Location().String() != toronto.String() {
			t.Fatalf("expected America/Toronto location, got %v", observed.Location())
		}
		_, offset := observed.Zone()
		if offset != -4*60*60 {
			t.Fatalf("expected daylight offset -04:00, got %d", offset)
		}
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "2026-07-01T10:30:00.000" {
			t.Fatalf("expected browser wall-clock state to remain unchanged, got %q", got)
		}
	})

	t.Run("validated typed Get uses the target field location while raw state stays raw", func(t *testing.T) {
		var observed time.Time
		var raw string
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().Timezone("America/Toronto"),
				components.NewInputResolvable[TestForm, string]("Name").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						var err error
						observed, err = ctxForm.GetTyped[time.Time](ctx, "StartTime")
						if err != nil {
							return state, err
						}
						raw, err = ctx.GetRaw("StartTime")
						return state, err
					}),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		data := url.Values{
			"StartTime": {"2026-01-15T10:30:00.000"},
			"Name":      {"changed"},
		}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := manager.RunLiveLifecycle("Name"); err != nil {
			t.Fatal(err)
		}

		if observed.Location().String() != toronto.String() {
			t.Fatalf("expected America/Toronto location, got %v", observed.Location())
		}
		_, offset := observed.Zone()
		if offset != -5*60*60 {
			t.Fatalf("expected standard offset -05:00, got %d", offset)
		}
		if raw != "2026-01-15T10:30:00.000" {
			t.Fatalf("expected untouched raw state, got %q", raw)
		}
	})

	t.Run("custom time package locations are supported", func(t *testing.T) {
		location := time.FixedZone("Broadcast", 9*60*60+30*60)
		var observed time.Time
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().Location(location),
				components.NewInputResolvable[TestForm, string]("Name").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						var err error
						observed, err = ctxForm.GetTyped[time.Time](ctx, "StartTime")
						return state, err
					}),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			"StartTime": {"2026-01-15T10:30:00.000"},
			"Name":      {"changed"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := manager.RunLiveLifecycle("Name"); err != nil {
			t.Fatal(err)
		}
		if observed.Location() != location {
			t.Fatalf("expected custom location pointer, got %v", observed.Location())
		}
		_, offset := observed.Zone()
		if offset != 9*60*60+30*60 {
			t.Fatalf("expected custom offset +09:30, got %d", offset)
		}
	})

	// A time-only value is a clock in UTC, whatever the field's location: in
	// a zone, year 0 is in local mean time, an offset in odd seconds.
	t.Run("time-only typed Get keeps its wall clock, in UTC", func(t *testing.T) {
		losAngeles, err := time.LoadLocation("America/Los_Angeles")
		if err != nil {
			t.Fatal(err)
		}
		var observed time.Time
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").
					ShowTime().
					HideCalendar().
					LocationFn(func(ctx *ctxForm.Field[TestForm]) *time.Location {
						return losAngeles
					}),
				components.NewInputResolvable[TestForm, string]("Name").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						var err error
						observed, err = ctxForm.GetTyped[time.Time](ctx, "StartTime")
						return state, err
					}),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			"StartTime": {"0001-01-01T10:45:30.000"},
			"Name":      {"changed"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := manager.RunLiveLifecycle("Name"); err != nil {
			t.Fatal(err)
		}

		if observed.Location() != time.UTC {
			t.Fatalf("expected the clock in UTC, got %v", observed.Location())
		}
		if observed.Year() != 0 || observed.Month() != time.January || observed.Day() != 1 {
			t.Fatalf("expected the time-only value on 0000-01-01, got %v", observed)
		}
		if observed.Hour() != 10 || observed.Minute() != 45 || observed.Second() != 30 {
			t.Fatalf("expected wall clock 10:45:30, got %02d:%02d:%02d", observed.Hour(), observed.Minute(), observed.Second())
		}
	})

	t.Run("time-only display keeps a year-zero UTC clock", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").
					ShowTime().
					ShowSeconds().
					HideCalendar().
					Timezone("America/Toronto"),
			)

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			"StartTime": {"0000-01-01T00:01:12Z"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		// The picker is given the clock on the date it writes.
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "0001-01-01T00:01:12.000" {
			t.Fatalf("expected the time-only clock to remain unchanged, got %q", got)
		}
	})

	t.Run("load converts model state for display and action preserves the instant", func(t *testing.T) {
		originalLocation := config.Config.TimeZone
		config.Config.TimeZone = time.UTC
		t.Cleanup(func() { config.Config.TimeZone = originalLocation })

		var captured time.Time
		var capturedFormValue string
		f := GetNewTestForm(driver).
			Schema(components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().Timezone("America/Toronto")).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr

				}

				captured = model.StartTime
				capturedFormValue = ctx.FormValues().Get("StartTime")
				return nil
			})

		ctx := basicEmptyCtx()
		loadManager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			"StartTime": {"2026-07-01T14:30:00.000"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := loadManager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "2026-07-01T10:30:00.000" {
			t.Fatalf("expected Toronto display state, got %q", got)
		}

		actionManager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			"StartTime": {"2026-07-01T10:30:00.000"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := actionManager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}
		expected := time.Date(2026, time.July, 1, 14, 30, 0, 0, time.UTC)
		if !captured.Equal(expected) {
			t.Fatalf("expected action instant %v, got %v", expected, captured)
		}
		if capturedFormValue != "2026-07-01T10:30:00.000" {
			t.Fatalf("expected callback form state to remain a wall clock, got %q", capturedFormValue)
		}
	})

	t.Run("form fill hooks do not double-convert picker-local values", func(t *testing.T) {
		edmonton, err := time.LoadLocation("America/Edmonton")
		if err != nil {
			t.Fatal(err)
		}
		originalLocation := config.Config.TimeZone
		config.Config.TimeZone = time.UTC
		t.Cleanup(func() { config.Config.TimeZone = originalLocation })

		instant := time.Date(2026, time.June, 29, 16, 0, 0, 0, time.UTC)
		var stateSeenByHook string
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().Location(edmonton),
			).
			MutateStateBeforeFill(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				stateSeenByHook = ctx.FormValues().Get("StartTime")
				return ctx.SetStateValue("StartTime", formstate.Present(instant.In(edmonton).Format("2006-01-02T15:04:05.000")))
			}).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			"StartTime": {"2026-06-29T16:00:00.000"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if stateSeenByHook != "2026-06-29T10:00:00.000" {
			t.Fatalf("expected hook to receive Edmonton display state, got %q", stateSeenByHook)
		}
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "2026-06-29T10:00:00.000" {
			t.Fatalf("expected hook value to avoid a second timezone conversion, got %q", got)
		}
	})

	t.Run("date rules compare instants across field and threshold timezones", func(t *testing.T) {
		mountain, err := time.LoadLocation("America/Denver")
		if err != nil {
			t.Fatal(err)
		}
		minimum := time.Date(2026, time.July, 1, 10, 0, 0, 0, mountain)
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().
					Timezone("America/Los_Angeles").
					DateAfter(minimum),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			// 09:30 PDT is 16:30 UTC, which is after 10:00 MDT at 16:00 UTC.
			"StartTime": {"2026-07-01T09:30:00.000"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := manager.ResolveTarget("StartTime"); err != nil {
			t.Fatalf("expected cross-zone value to pass DateAfter: %v", err)
		}

		manager = newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			// 08:30 PDT is 15:30 UTC, which is before the same threshold.
			"StartTime": {"2026-07-01T08:30:00.000"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := manager.ResolveTarget("StartTime"); err == nil {
			t.Fatal("expected cross-zone value before the threshold to fail DateAfter")
		}
	})

	t.Run("date equality compares the same instant across timezones", func(t *testing.T) {
		mountain, err := time.LoadLocation("America/Denver")
		if err != nil {
			t.Fatal(err)
		}
		exact := time.Date(2026, time.January, 15, 10, 0, 0, 0, mountain)
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().
					Timezone("America/Los_Angeles").
					DateEquals(exact),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			// 09:00 PST and 10:00 MST are both 17:00 UTC.
			"StartTime": {"2026-01-15T09:00:00.000"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := manager.ResolveTarget("StartTime"); err != nil {
			t.Fatalf("expected equal cross-zone instants to pass DateEquals: %v", err)
		}
	})

	// The server's own zone must not leak into a default: pin it away from the
	// picker's zone so these hold on any machine.
	pinServerZone := func(t *testing.T, location *time.Location) {
		t.Helper()
		originalLocation := config.Config.TimeZone
		config.Config.TimeZone = location
		t.Cleanup(func() { config.Config.TimeZone = originalLocation })
	}

	t.Run("datetime defaults render in the resolved picker location", func(t *testing.T) {
		pinServerZone(t, time.UTC)
		defaultTime := time.Date(2026, time.July, 1, 14, 30, 0, 0, time.UTC)
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().
					LocationFn(func(ctx *ctxForm.Field[TestForm]) *time.Location {
						return toronto
					}).
					DefaultValue(defaultTime),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "2026-07-01T10:30:00.000" {
			t.Fatalf("expected Toronto default wall clock, got %q", got)
		}
	})

	t.Run("callback defaults use the resolved picker location", func(t *testing.T) {
		tokyo, err := time.LoadLocation("Asia/Tokyo")
		if err != nil {
			t.Fatal(err)
		}
		pinServerZone(t, tokyo)
		defaultTime := time.Date(2026, time.January, 15, 15, 30, 0, 0, time.UTC)
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").ShowTime().
					Timezone("America/Toronto").
					DefaultValueFn(func(ctx *ctxForm.Field[TestForm]) time.Time {
						return defaultTime
					}),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "2026-01-15T10:30:00.000" {
			t.Fatalf("expected Toronto callback default wall clock, got %q", got)
		}
	})

	t.Run("time-only defaults preserve clock components", func(t *testing.T) {
		defaultClock := time.Date(1, time.January, 1, 10, 45, 30, 0, time.UTC)
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").
					Timezone("America/Toronto").
					ShowTime().
					HideCalendar().
					DefaultValue(defaultClock),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "0001-01-01T10:45:30.000" {
			t.Fatalf("expected time-only clock to remain 10:45:30, got %q", got)
		}
	})

	t.Run("zero time defaults remain empty", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").
					Timezone("America/Toronto").
					DefaultValue(time.Time{}),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if got := result.FieldsMap["StartTime"].GetValue()[0]; got != "" {
			t.Fatalf("expected zero default to remain empty, got %q", got)
		}
	})

	t.Run("invalid static IANA timezone fails during configuration", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected invalid timezone to panic")
			}
		}()
		components.NewTimeResolvable[TestForm, time.Time]("StartTime").Timezone("Not/A_Real_Zone")
	})
}

func TestRunValidationLifecycle(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	// We use IgnoreAllFieldValidation to focus purely on the flow, not verification itself.
	t.Run("MutateStateBeforeValidation", func(t *testing.T) {
		t.Run("modifies state before validation", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name"),
				).
				MutateStateBeforeValidation(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					return ctx.SetStateValue("name", formstate.Present("ModifiedName"))
				}).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil }).AfterAction(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

			data := map[string][]string{"name": {"Original"}}
			ctx := basicEmptyCtx()

			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err != nil {
				t.Fatal(err)
			}

			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"ModifiedName"}, Length: 1},
			})
		})

		t.Run("returns error stops execution", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(components.NewInputResolvable[TestForm, string]("name")).
				MutateStateBeforeValidation(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					return errors.New("block validation")
				})

			data := map[string][]string{"name": {"Original"}}
			ctx := basicEmptyCtx()

			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunActionLifecycle()

			if err == nil {
				t.Error("Expected error, got nil")
			}
			if result != nil {
				t.Error("Expected nil result on error")
			}
		})
	})

	t.Run("test mutate form level state before validation", func(t *testing.T) {
		t.Run("simple mutation", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						MutateStateBeforeValidate(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return state + "-mutated", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil }).AfterAction(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"name": {"larry"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err != nil {
				t.Fatal(err)
			}

			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"larry-mutated"}, Length: 1},
			})
		})

		t.Run("failure in mutation stops process", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						MutateStateBeforeValidate(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return state + "-mutated", errors.New("error")
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"name": {"larry"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err == nil {
				t.Fatal(err)
			}
			if result != nil {
				t.Errorf("Expected nil result, got %v", result)
			}
		})

		t.Run("ensure that mutating state before validation allows rules to pass", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						Required().
						MutateStateBeforeValidate(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return "Now can pass required", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"name": {""}} // Empty data should fail the required rule
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err != nil {
				t.Fatal(err)
			}
			if !result.AllValidationPassed {
				t.Errorf("Expected validation to fail")
			}
		})
		t.Run("ensure that mutating state before validation allows rules to fail", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						Required().
						MutateStateBeforeValidate(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return "", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"name": {"This is required"}} // This should pass, but we'll mutate it and expect failure
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err != nil {
				t.Fatal(err)
			}
			if result.AllValidationPassed {
				t.Errorf("Expected validation to fail")
			}
		})
	})

	t.Run("Test Actions", func(t *testing.T) {
		t.Run("all action callbacks can fire", func(t *testing.T) {
			var runCount = 0
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name"),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				runCount += 1
				return nil
			}).BeforeAction(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				runCount += 1
				return nil
			}).AfterAction(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				runCount += 1
				return nil
			})
			ctx := basicEmptyCtx()
			data := map[string][]string{"name": {"Joe"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			_, err := manager.RunActionLifecycle()
			if err != nil {
				t.Fatal(err)
			}
			if runCount != 3 {
				t.Errorf("Expected all action callbacks to fire")
			}
		})
		t.Run("Ensure failure in before action callback prevents action", func(t *testing.T) {
			var actionRan = false
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name"),
				).
				BeforeAction(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					return errors.New("error")
				}).
				Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					actionRan = true
					return nil
				})

			ctx := basicEmptyCtx()
			data := map[string][]string{"name": {"Joe"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			_, err := manager.RunActionLifecycle()
			if err == nil {
				t.Fatal(err)
			}
			if actionRan {
				t.Errorf("Expected action callback to NOT fire")
			}
		})
		t.Run("Ensure validation failures prevent action from running", func(t *testing.T) {
			var actionRan = false
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("name").
						Required(),
				).
				Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					actionRan = true
					return nil
				})

			ctx := basicEmptyCtx()
			data := map[string][]string{"name": {""}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
			results, err := manager.RunActionLifecycle()
			if err != nil {
				t.Fatal(err)
			}
			if results.AllValidationPassed {
				t.Errorf("Expected validation to fail")
			}
			if actionRan {
				t.Errorf("Expected action callback to NOT fire")
			}
		})

		t.Run("Ensure action callbacks can rebuild the current form model", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name"),
				).BeforeAction(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				if err := ctx.SetStateValue("Name", formstate.Present("Name-before")); err != nil {
					return err
				}
				return nil
			}).
				Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
					model, modelErr := ctx.FormModel()
					if modelErr != nil {
						return modelErr
					}
					if model.Name != "Name-before" {
						t.Errorf("expected Action to rebuild the model after BeforeAction")
					}
					if err := ctx.SetStateValue("Name", formstate.Present("Name-before-during")); err != nil {
						return err
					}
					return nil
				}).AfterAction(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr
				}
				if model.Name != "Name-before-during" {
					t.Errorf("expected AfterAction to rebuild the latest form model")
				}
				return nil
			})
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {"Name"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			_, err := manager.RunActionLifecycle()
			if err != nil {
				t.Fatal(err)
			}
		})

		t.Run("Ensure parsing error stops action", func(t *testing.T) {
			var actionRan bool
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Age"),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				actionRan = true
				return nil
			})
			ctx := basicEmptyCtx()
			data := map[string][]string{"Age": {"This is not a number!"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err != nil {
				t.Errorf("A value the model cannot hold is a validation failure, got error %v", err)
			}
			if result == nil || result.AllValidationPassed || !result.FieldsMap["Age"].HasFailedValidation() {
				t.Errorf("Expected the Age field to fail validation")
			}
			if actionRan {
				t.Errorf("Expected action callback to NOT fire")
			}
		})

		t.Run("Ensure errors in actions early exists", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Age"),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				return errors.New("error")
			})
			ctx := basicEmptyCtx()
			data := map[string][]string{"Age": {"42"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err == nil {
				t.Errorf("Expected error, got nil")
			}
			if result != nil {
				t.Errorf("Expected nil result on error")
			}
		})
		t.Run("Ensure errors in after actions early exists", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Age"),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				return nil
			}).AfterAction(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				return errors.New("error")
			})
			ctx := basicEmptyCtx()
			data := map[string][]string{"Age": {"42"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunActionLifecycle()
			if err == nil {
				t.Errorf("Expected error, got nil")
			}
			if result != nil {
				t.Errorf("Expected nil result on error")
			}
		})
	})
}

func TestRunLiveLifecycle(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	t.Run("test simple internal state mutation", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "2", nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Age": {Name: "Age", Value: []string{"2"}, Length: 1},
		})
	})
	t.Run("after state updated can mutate submitted data directly", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name"),
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						if err := ctx.SetStateValue("Name", formstate.Present("Reset")); err != nil {
							return "", err
						}
						if got := ctx.FormValues().Get("Name"); got != "Reset" {
							t.Fatal("expected field and form submit state to share one source")
						}
						return state, nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Name": {"Original"}, "Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Name": {Name: "Name", Value: []string{"Reset"}, Length: 1},
			"Age":  {Name: "Age", Value: []string{"1"}, Length: 1},
		})
	})
	t.Run("after state updated can replace submitted data", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name"),
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						if err := ctx.ResetState(); err != nil {
							return "", err
						}
						if err := ctx.SetStateValue("Name", formstate.Present("Kept")); err != nil {
							return "", err
						}
						return state, nil
					}),
				components.NewInputResolvable[TestForm, string]("DrinkingAge"),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Name": {"Original"}, "Age": {"1"}, "DrinkingAge": {"18"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Name":        {Name: "Name", Value: []string{"Kept"}, Length: 1},
			"Age":         {Name: "Age", Value: []string{"1"}, Length: 1},
			"DrinkingAge": {Name: "DrinkingAge", Value: []string{}, Length: 0},
		})
	})
	t.Run("after state updated can replace submitted data and clear text areas", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						if err := ctx.ResetState(); err != nil {
							return "", err
						}
						if err := ctx.SetStateValue("Age", formstate.Present(state)); err != nil {
							return "", err
						}
						return state, nil
					}),
				components.NewTextAreaResolvable[TestForm, string]("Name"),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Name": {"Original text"}, "Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Name": {Name: "Name", Value: []string{}, Length: 0},
			"Age":  {Name: "Age", Value: []string{"1"}, Length: 1},
		})
	})
	t.Run("after state updated sees canonical switch values", func(t *testing.T) {
		var captured []string
		f := GetNewTestForm(driver).
			Schema(
				components.NewSwitchResolvable[TestForm, bool]("Active").
					Live().
					AfterStateUpdated(func(state bool, ctx *ctxForm.Field[TestForm]) (bool, error) {
						captured = append([]string{}, ctx.FormValues()["Active"]...)
						return state, nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Active": {"true", "false"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Active")
		if err != nil {
			t.Fatal(err)
		}
		if !arrcmp(captured, []string{"true"}) {
			t.Fatalf("expected canonical switch data in callback, got %#v", captured)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Active": {Name: "Active", Value: []string{"true"}, Length: 1},
		})
	})
	t.Run("format state using only changes rendered values", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Trigger").Live(),
				components.NewInputResolvable[TestForm, string]("Name").
					FormatStateUsing(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "Rendered", nil
					}),
				components.NewInputResolvable[TestForm, string]("DrinkingAge").
					FormatStateUsing(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						name, err := ctx.Get("Name")
						if err != nil {
							return "", err
						}
						return name, nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Trigger": {"1"}, "Name": {"Original"}, "DrinkingAge": {"18"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Trigger")
		if err != nil {
			t.Fatal(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Trigger":     {Name: "Trigger", Value: []string{"1"}, Length: 1},
			"Name":        {Name: "Name", Value: []string{"Rendered"}, Length: 1},
			"DrinkingAge": {Name: "DrinkingAge", Value: []string{"Original"}, Length: 1},
		})
		if got := manager.FormCtx.FormValues().Get("Name"); got != "Original" {
			t.Fatalf("expected format state to leave canonical data alone, got %q", got)
		}
	})
	t.Run("format state using runs after validation", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Trigger").Live(),
				components.NewInputResolvable[TestForm, string]("Name").
					Required().
					FormatStateUsing(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "Rendered", nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Trigger": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("Name"))
		result, err := manager.RunLiveLifecycle("Trigger")
		if err != nil {
			t.Fatal(err)
		}
		name := result.FieldsMap["Name"]
		if !name.HasFailedValidation() {
			t.Fatal("expected validation to run against the unformatted state")
		}
		if !arrcmp(name.GetValue(), []string{"Rendered"}) {
			t.Fatalf("expected rendered formatted value, got %#v", name.GetValue())
		}
	})
	t.Run("returning an error exits the request", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "2", errors.New("error")
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err == nil {
			t.Fatal(err)
		}
		if result != nil {
			t.Errorf("Expected nil result, got %v", result)
		}
	})
	t.Run("Not found target field results in error", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema().Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("DoesntExit")
		if err == nil {
			t.Fatal(err)
		}
		if result != nil {
			t.Errorf("Expected nil result, got %v", result)
		}
	})
	t.Run("AfterStateUpdated is never called when the current not doesn't pass validation", func(t *testing.T) {
		ran := 0
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					Rules(
						rules.Numeric(),
					).
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						ran++
						return "2", nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"NOT an numeric!!"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("Age"))
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}
		if result == nil {
			t.Fatal("Expected rendered form result")
		}
		if len(result.FieldsMap["Age"].GetValidationMessages()) == 0 {
			t.Errorf("Expected Age field to show validation messages")
		}
		if ran != 0 {
			t.Errorf("Expected AfterStateUpdated to not be called, but it was")
		}
	})
	t.Run("validating Get on the same date time field does not recurse", func(t *testing.T) {
		ran := 0
		f := GetNewTestForm(driver).
			Schema(
				components.NewTimeResolvable[TestForm, time.Time]("StartTime").
					ShowTime().
					HideCalendar().
					Live().
					ValidateFn(func(ctx *ctxForm.Field[TestForm]) error {
						value, err := ctx.Get("StartTime")
						if err != nil {
							return err
						}
						if value == "0001-01-01T10:00:00.000" {
							return errors.New("self get should still allow custom validation errors")
						}
						return nil
					}).
					AfterStateUpdated(func(state time.Time, ctx *ctxForm.Field[TestForm]) (time.Time, error) {
						ran++
						return state, nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"StartTime": {"0001-01-01T10:00:00.000"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("StartTime"))

		result, err := manager.RunLiveLifecycle("StartTime")
		if err != nil {
			t.Fatal(err)
		}
		if ran != 0 {
			t.Errorf("Expected AfterStateUpdated to not run, got %d", ran)
		}
		messages := result.FieldsMap["StartTime"].GetValidationMessages()
		if len(messages) != 1 || messages[0] != "self get should still allow custom validation errors" {
			t.Fatalf("Expected custom validation error, got %v", messages)
		}
	})

	// Mutation via Set
	t.Run("Set mutation", func(t *testing.T) {
		t.Run("simple mutation", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name"),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							ctx.SetFn("Name", "Larry")
							return "2", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {"Harry"}, "Age": {"1"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"Age":  {Name: "Age", Value: []string{"2"}, Length: 1},
				"Name": {Name: "Name", Value: []string{"Larry"}, Length: 1},
			})
		})
		t.Run("wrong set target results in error at user's discretion", func(t *testing.T) {
			withoutInternalAsserts(t)

			var internalError error
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name"),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							internalError = ctx.SetFn("Doesnt exist!", "Larry")
							return "2", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {"Harry"}, "Age": {"1"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}
			if internalError == nil {
				t.Fatal("Expected error to be propagated and handled by caller method")
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"Age":  {Name: "Age", Value: []string{"2"}, Length: 1},
				"Name": {Name: "Name", Value: []string{"Harry"}, Length: 1},
			})
		})
		t.Run("mutation chain", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name").
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return state + "-mutated", nil
						}),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							ctx.SetFn("Name", "Larry")
							return "2", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {"Harry"}, "Age": {"1"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"Age":  {Name: "Age", Value: []string{"2"}, Length: 1},
				"Name": {Name: "Name", Value: []string{"Larry-mutated"}, Length: 1},
			})
		})
		t.Run("mutation chain errors are handled by originator", func(t *testing.T) {
			var propagatedError error
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name").
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return state, errors.New("error")
						}),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							propagatedError = ctx.SetFn("Name", "Larry")
							return "2", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {"Harry"}, "Age": {"1"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}
			if propagatedError == nil {
				t.Fatal("Expected error to be propagated and handled by caller method")
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"Age":  {Name: "Age", Value: []string{"2"}, Length: 1},
				"Name": {Name: "Name", Value: []string{"Larry"}, Length: 1},
			})
		})

		t.Run("Mutation will also validate local field", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name").
						Required(),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						Required().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							return "", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {""}, "Age": {"1"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("Age"))
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}

			// Check age was validated but name was not
			if len(result.FieldsMap["Name"].GetValidationMessages()) != 0 {
				t.Errorf("Expected Name field to not be validated, got %v", result.FieldsMap["Name"].GetValidationMessages())
			}
			if len(result.FieldsMap["Age"].GetValidationMessages()) == 0 {
				t.Errorf("Expected Age field to be validated, got %v", result.FieldsMap["Age"].GetValidationMessages())
			}
		})

		t.Run("Mutation does not validate an untouched target", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name").
						Required(),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						Required().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							ctx.SetFn("Name", "")
							return "", nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {""}, "Age": {"1"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("Age"))
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}

			if len(result.FieldsMap["Name"].GetValidationMessages()) != 0 {
				t.Errorf("Expected untouched Name field to skip validation, got %v", result.FieldsMap["Name"].GetValidationMessages())
			}
			if len(result.FieldsMap["Age"].GetValidationMessages()) == 0 {
				t.Errorf("Expected Age field to be validated, got %v", result.FieldsMap["Age"].GetValidationMessages())
			}
			if result.TouchedFields.Contains("Name") {
				t.Error("Expected programmatically updated Name field to remain untouched")
			}
			if !result.TouchedFields.Contains("Age") {
				t.Error("Expected user-updated Age field to remain touched")
			}
		})

		t.Run("Mutation validates a target already touched by the user", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Name").
						Required(),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							ctx.SetFn("Name", "")
							return state, nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Name": {""}, "Age": {"1"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("Age", "Name"))
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}

			if len(result.FieldsMap["Name"].GetValidationMessages()) == 0 {
				t.Error("Expected previously touched Name field to be validated")
			}
			if result.TouchedFields.Contains("Name") {
				t.Error("Expected Set not to reclassify Name as touched during this resolution")
			}
		})
	})

	t.Run("get mutation", func(t *testing.T) {
		t.Run("Simple get request", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("DrinkingAge"),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							value, _ := ctx.Get("DrinkingAge") // Make our user always the drinking age🍻
							return value, nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"DrinkingAge": {"18"}, "Age": {"15"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"Age":         {Name: "Age", Value: []string{"18"}, Length: 1},
				"DrinkingAge": {Name: "DrinkingAge", Value: []string{"18"}, Length: 1},
			})
		})
		t.Run("Wrong path results in error", func(t *testing.T) {
			withoutInternalAsserts(t)

			var propogatedError error
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							var value string
							value, propogatedError = ctx.Get("DoesntExist")
							return value, nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"DrinkingAge": {"18"}, "Age": {"15"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}
			if propogatedError == nil {
				t.Fatal("Expected error to be propagated so it can be handled by caller method")
			}
			// Since a missed path returns an empty string array, we can check that as well if a user forgets to check their errors
			ValidateResult(t, result, map[string]FormFieldResult{
				"Age": {Name: "Age", Value: []string{""}, Length: 1},
			})
		})
		t.Run("get a value from a field that has no value", func(t *testing.T) {
			f := GetNewTestForm(driver).
				Schema(
					components.NewInputResolvable[TestForm, string]("Job"),
					components.NewInputResolvable[TestForm, string]("Age").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							value, _ := ctx.Get("Job")
							if len(value) != 0 {
								t.Errorf("Expected empty array, got %v", value)
							}
							return value, nil
						}),
				).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
			ctx := basicEmptyCtx()
			data := map[string][]string{"Age": {"15"}}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Age")
			if err != nil {
				t.Fatal(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"Age": {Name: "Age", Value: []string{""}, Length: 1},
				"Job": {Name: "Job", Value: []string{}, Length: 0},
			})
		})
	})

	// relative pathing
	t.Run("relative pathing", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				layout.NewCardResolvable[TestForm]("card").
					Schema(
						components.NewInputResolvable[TestForm, string]("B").
							AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
								ctx.Set("C", state)
								return state, nil
							}),
						components.NewInputResolvable[TestForm, string]("C"),
					),
				components.NewInputResolvable[TestForm, string]("A").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						ctx.SetFn("./card/B", "q")
						return "q", nil
					}),
			)
		ctx := basicEmptyCtx()
		data := map[string][]string{
			"A":       {"x"},
			"card::B": {"y"},
			"card::C": {"z"},
		}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("A")
		if err != nil {
			t.Fatal(err)
		}

		ValidateResult(t, result, map[string]FormFieldResult{
			"card": {Name: "card", Value: []string{}, Length: 0},
			"A":    {Name: "A", Value: []string{"q"}, Length: 1},
			"B":    {Name: "B", Value: []string{"q"}, Length: 1},
			"C":    {Name: "C", Value: []string{"q"}, Length: 1},
		})
	})

	// multi use
	t.Run("multiple set and get calls work in order", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age"),
				components.NewInputResolvable[TestForm, string]("DrinkingAge").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						err := ctx.SetFn("Age", "2")
						if err != nil {
							t.Errorf("Expected no error, got %v", err)
						}
						value, err := ctx.Get("Age")
						if err != nil {
							t.Errorf("Expected no error, got %v", err)
						}
						if value != "2" {
							t.Errorf("Expected value to be 2, got %v", value)
						}
						return "10", nil
					}),
			)
		ctx := basicEmptyCtx()
		data := map[string][]string{"DrinkingAge": {"18"}, "Age": {"15"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("DrinkingAge")
		if err != nil {
			t.Fatal(err)
		}
		// Since a missed path returns an empty string array, we can check that as well if a user forgets to check their errors
		ValidateResult(t, result, map[string]FormFieldResult{
			"Age":         {Name: "Age", Value: []string{"2"}, Length: 1},
			"DrinkingAge": {Name: "DrinkingAge", Value: []string{"10"}, Length: 1},
		})
	})

	// validation
	t.Run("AfterStateUpdated has its validation run after internal state mutated", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					Required().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "", nil // Change it to a value that doesn't pass required, even though original value does
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}} // Should pass by default, but well change it to not pass
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("Age"))
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}

		if len(result.FieldsMap["Age"].GetValidationMessages()) == 0 {
			t.Errorf("Expected Age field fail validation, got %v", result.FieldsMap["Age"].GetValidationMessages())
		}
	})

	t.Run("live validation failure returns form result", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("A").
					Live().
					In("aa").
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return state, nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"A": {"bb"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewCustomFieldValidation("A"))
		result, err := manager.RunLiveLifecycle("A")
		if err != nil {
			t.Fatal(err)
		}
		if result == nil {
			t.Fatal("expected form result")
		}
		messages := result.FieldsMap["A"].GetValidationMessages()
		if len(messages) == 0 {
			t.Fatal("expected A field validation messages")
		}
		if got := result.FieldsMap["A"].GetValue(); len(got) != 1 || got[0] != "bb" {
			t.Fatalf("expected invalid live input to remain visible, got %#v", got)
		}
	})

	// Return values
	t.Run("AfterStateUpdated returns null we expect an empty array for its value", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, []string]("Age").
					Live().
					AfterStateUpdated(func(state []string, ctx *ctxForm.Field[TestForm]) ([]string, error) {
						return nil, nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Age": {Name: "Age", Value: []string{}, Length: 0},
		})
	})
	t.Run("AfterStateUpdated returns empty array we expect an empty array", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, []string]("Age").
					Live().
					AfterStateUpdated(func(state []string, ctx *ctxForm.Field[TestForm]) ([]string, error) {
						return []string{}, nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err != nil {
			t.Fatal(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"Age": {Name: "Age", Value: []string{}, Length: 0},
		})
	})

	// Cannot Run live tests
	t.Run("cannot run a live lifecycle on a field not marked live", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "2", nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err == nil {
			t.Fatal(err)
		}
		if result != nil {
			t.Errorf("Expected nil result, got %v", result)
		}
	})
	t.Run("cannot run a live lifecycle on a field marked disabled", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					Disabled().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "2", nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err == nil {
			t.Fatal(err)
		}
		if result != nil {
			t.Errorf("Expected nil result, got %v", result)
		}
	})
	t.Run("cannot run a live lifecycle on a field marked readonly", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Age").
					Live().
					ReadOnly().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						return "2", nil
					}),
			).Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := basicEmptyCtx()
		data := map[string][]string{"Age": {"1"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLiveLifecycle("Age")
		if err == nil {
			t.Fatal(err)
		}
		if result != nil {
			t.Errorf("Expected nil result, got %v", result)
		}
	})
}

// Regression: every edit was previously updating the FIRST record because
// the action lifecycle's "drop fields not in the form" pass also stripped
// the model's ID - which isn't a user-defined form field. The decoded
// struct ended up with ID=0 and the array driver's Upsert matched the
// first record with id "0". This test pins the fix in lifecycle.go
// (re-attaching the ID from FormCtx.TargetID after the filter).
func TestRunActionLifecyclePreservesTargetID(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	t.Run("ID is preserved on the decoded model so Action sees the correct record", func(t *testing.T) {
		var captured *TestForm
		f := GetNewTestForm(driver).
			Schema(components.NewInputResolvable[TestForm, string]("Name")).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr

				}

				cp := *model
				captured = &cp
				return nil
			})

		// Simulate an edit submission for record id=42 with form data
		// that does NOT include any explicit "ID" field - exactly what
		// the browser actually posts (the form has no ID input).
		ctx := ctxForm.NewFormSubmitContextWithTargetID[TestForm](
			httptest.NewRequest("POST", "/edit/42/form/action", nil),
			httptest.NewRecorder(),
			&TestForm{Id: 42},
			enum.FormOperationEdit,
			"42",
			driver,
		)
		data := map[string][]string{"Name": {"Updated Name"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if captured == nil {
			t.Fatal("Action callback never fired - should have captured the model")
		}
		if captured.Id != 42 {
			t.Errorf("Expected decoded model.Id=42, got %d - ID was stripped by the allowed-fields filter and never re-attached", captured.Id)
		}
		if captured.Name != "Updated Name" {
			t.Errorf("Expected Name='Updated Name', got %q", captured.Name)
		}
	})

	t.Run("ID is left at 0 when TargetID is empty (Create flow, no record yet)", func(t *testing.T) {
		// Defensive: on Create there's no record id in the URL. We must
		// NOT fabricate one - the driver assigns it on insert. Empty
		// TargetID should leave the model's ID at its zero value.
		var captured *TestForm
		f := GetNewTestForm(driver).
			Schema(components.NewInputResolvable[TestForm, string]("Name")).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr

				}

				cp := *model
				captured = &cp
				return nil
			})
		ctx := basicEmptyCtx() // TargetID == ""
		data := map[string][]string{"Name": {"New record"}}
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if captured == nil {
			t.Fatal("Action callback never fired")
		}
		if captured.Id != 0 {
			t.Errorf("Expected Id=0 when TargetID empty, got %d", captured.Id)
		}
	})
}

func TestLockedFieldActionLifecycle(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	newEditCtx := func(model *TestForm) *ctxForm.FormSubmit[TestForm] {
		return ctxForm.NewFormSubmitContextWithTargetID[TestForm](
			httptest.NewRequest("POST", "/edit/42/form/action", nil),
			httptest.NewRecorder(),
			model,
			enum.FormOperationEdit,
			"42",
			driver,
		)
	}

	t.Run("disabled field is skipped when omitted from submit", func(t *testing.T) {
		actionRan := false
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name"),
				components.NewInputResolvable[TestForm, int]("Age").Disabled().Required(),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				actionRan = true
				return nil
			})

		ctx := newEditCtx(&TestForm{Id: 42, Name: "Original", Age: 44})
		manager := newLifecycleManager[TestForm](
			f.Resolve(ctx),
			url.Values{"Name": {"Updated"}},
			ctx,
			options.NewIncludeAllFieldValidation(),
		)
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if !results.AllValidationPassed {
			t.Fatal("expected disabled omitted field to skip validation")
		}
		if !actionRan {
			t.Fatal("expected action to run")
		}
	})

	t.Run("disabled field preserves backing state in the effective form model", func(t *testing.T) {
		var captured *TestForm
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name"),
				components.NewInputResolvable[TestForm, int]("Age").Disabled(),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr

				}

				cp := *model
				captured = &cp
				return nil
			})

		ctx := newEditCtx(&TestForm{Id: 42, Name: "Original", Age: 44})
		manager := newLifecycleManager[TestForm](
			f.Resolve(ctx),
			url.Values{"Name": {"Updated"}, "Age": {"999"}},
			ctx,
			options.NewIncludeAllFieldValidation(),
		)
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if !results.AllValidationPassed {
			t.Fatal("expected disabled submitted field to skip validation")
		}
		if captured == nil {
			t.Fatal("Action callback never fired")
		}
		if captured.Age != 44 {
			t.Fatalf("expected disabled field to preserve backing value 44, got %d", captured.Age)
		}
	})

	t.Run("readonly field skips normal action validation", func(t *testing.T) {
		actionRan := false
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name"),
				components.NewInputResolvable[TestForm, string]("Age").ReadOnly().In("44"),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				actionRan = true
				return nil
			})

		ctx := newEditCtx(&TestForm{Id: 42, Name: "Original", Age: 44})
		manager := newLifecycleManager[TestForm](
			f.Resolve(ctx),
			url.Values{"Name": {"Updated"}, "Age": {"999"}},
			ctx,
			options.NewIncludeAllFieldValidation(),
		)
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if !results.AllValidationPassed {
			t.Fatal("expected readonly submitted field to skip normal validation")
		}
		if !actionRan {
			t.Fatal("expected action to run")
		}
	})

	t.Run("Get validates disabled field state", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name").
					MutateStateBeforeValidate(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						_, err := ctx.Get("Age")
						return state, err
					}),
				components.NewInputResolvable[TestForm, string]("Age").Disabled().In("44"),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				t.Fatal("action should not run after Get fails validation")
				return nil
			})

		ctx := newEditCtx(&TestForm{Id: 42, Name: "Original", Age: 44})
		manager := newLifecycleManager[TestForm](
			f.Resolve(ctx),
			url.Values{"Name": {"Updated"}, "Age": {"999"}},
			ctx,
			options.NewIncludeAllFieldValidation(),
		)
		_, err := manager.RunActionLifecycle()
		var validationErr *form.FieldValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected Get to return a field validation error, got %v", err)
		}
	})

	t.Run("Get validates readonly field state", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name").
					MutateStateBeforeValidate(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						_, err := ctx.Get("Age")
						return state, err
					}),
				components.NewInputResolvable[TestForm, string]("Age").ReadOnly().In("44"),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				t.Fatal("action should not run after Get fails validation")
				return nil
			})

		ctx := newEditCtx(&TestForm{Id: 42, Name: "Original", Age: 44})
		manager := newLifecycleManager[TestForm](
			f.Resolve(ctx),
			url.Values{"Name": {"Updated"}, "Age": {"999"}},
			ctx,
			options.NewIncludeAllFieldValidation(),
		)
		_, err := manager.RunActionLifecycle()
		var validationErr *form.FieldValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected Get to return a field validation error, got %v", err)
		}
	})

	t.Run("readonly Get uses the current form state", func(t *testing.T) {
		var observed string
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name").
					MutateStateBeforeValidate(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
						var err error
						observed, err = ctx.Get("Age")
						if err != nil {
							return state, err
						}
						return state, nil
					}),
				components.NewInputResolvable[TestForm, int]("Age").ReadOnly(),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

		ctx := newEditCtx(&TestForm{Id: 42, Name: "Original", Age: 44})
		manager := newLifecycleManager[TestForm](
			f.Resolve(ctx),
			url.Values{"Name": {"Updated"}, "Age": {"999"}},
			ctx,
			options.NewIncludeAllFieldValidation(),
		)
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if !results.AllValidationPassed {
			t.Fatal("expected readonly field to skip normal validation")
		}
		if observed != "999" {
			t.Fatalf("expected Get on readonly field to return current form value 999, got %q", observed)
		}
	})

	t.Run("readonly dehydrated field writes current form state", func(t *testing.T) {
		var captured *TestForm
		f := GetNewTestForm(driver).
			Schema(
				components.NewInputResolvable[TestForm, string]("Name"),
				components.NewInputResolvable[TestForm, int]("Age").ReadOnly().Dehydrated(),
			).
			Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr

				}

				cp := *model
				captured = &cp
				return nil
			})

		ctx := newEditCtx(&TestForm{Id: 42, Name: "Original", Age: 44})
		manager := newLifecycleManager[TestForm](
			f.Resolve(ctx),
			url.Values{"Name": {"Updated"}, "Age": {"999"}},
			ctx,
			options.NewIncludeAllFieldValidation(),
		)
		results, err := manager.RunActionLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		if !results.AllValidationPassed {
			t.Fatal("expected readonly dehydrated field to skip normal validation")
		}
		if captured == nil {
			t.Fatal("Action callback never fired")
		}
		if captured.Age != 999 {
			t.Fatalf("expected dehydrated readonly field to use current form value 999, got %d", captured.Age)
		}
	})
}

type FormFieldResult struct {
	Value  []string
	Length int
	Name   string
}

func basicEmptyCtx() *ctxForm.FormSubmit[TestForm] {
	return ctxForm.NewFormSubmitContext[TestForm](
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
		&TestForm{},
		enum.FormOperationCreate,
		driver,
	)
}

func ValidateResult(t *testing.T, result *field.FormResolutionResult, expected map[string]FormFieldResult) {
	if !result.AllValidationPassed {
		t.Errorf("Expected all fields to be valid")
	}
	if len(result.FieldsMap) != len(expected) {
		t.Errorf("Expected %d fields, got %d", len(expected), len(result.Fields))
	}
	for _, f := range result.Fields {
		if expected[f.GetName()].Length != len(f.GetValue()) {
			t.Errorf("Expected field %s to have length %d, got %d", f.GetName(), expected[f.GetName()].Length, len(f.GetValue()))
		}
		if !arrcmp(expected[f.GetName()].Value, f.GetValue()) {
			t.Errorf("Expected field %s to have value %s, got %s", f.GetName(), expected[f.GetName()].Value, f.GetValue()[0])
		}
		if expected[f.GetName()].Name != f.GetName() {
			t.Errorf("Expected field %s to have name %s, got %s", f.GetName(), f.GetName(), expected[f.GetName()].Name)
		}

	}
}

func arrcmp(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func GetNewTestForm(driver driver2.IDriver[TestForm]) *form.FormDefinitionResolvable[TestForm] {
	return form.NewForm[TestForm](driver).AfterAction(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
}

func TestDisabledLayoutPropagation(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	t.Run("disabled layout disables all nested fields and sub-layouts", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				layout.NewGridResolvable[TestForm]("outer").
					Disabled().
					Schema(
						components.NewInputResolvable[TestForm, string]("name"),
						layout.NewCardResolvable[TestForm]("inner").
							Schema(
								components.NewInputResolvable[TestForm, string]("age"),
							),
					),
			)

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), map[string][]string{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}

		if len(result.FieldsMap) == 0 {
			t.Fatal("expected resolved fields, got none")
		}
		// Every node in the subtree (the grid, the nested card, and both
		// leaf inputs) must be disabled because the grid is disabled.
		for key, fld := range result.FieldsMap {
			if !fld.IsDisabled() {
				t.Errorf("expected field %q to be disabled by ancestor layout", key)
			}
		}
	})

	t.Run("non-disabled layout leaves nested fields enabled", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				layout.NewGridResolvable[TestForm]("outer").
					Schema(
						components.NewInputResolvable[TestForm, string]("name"),
					),
			)

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), map[string][]string{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}

		for key, fld := range result.FieldsMap {
			if fld.IsDisabled() {
				t.Errorf("expected field %q to remain enabled, but it was disabled", key)
			}
		}
	})

	t.Run("DisabledFn resolving true propagates to children", func(t *testing.T) {
		f := GetNewTestForm(driver).
			Schema(
				layout.NewGridResolvable[TestForm]("outer").
					DisabledFn(func(ctx *ctxForm.Field[TestForm]) bool { return true }).
					Schema(
						components.NewInputResolvable[TestForm, string]("name"),
					),
			)

		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), map[string][]string{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}

		for key, fld := range result.FieldsMap {
			if !fld.IsDisabled() {
				t.Errorf("expected field %q to be disabled via DisabledFn ancestor", key)
			}
		}
	})
}
