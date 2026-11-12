package form_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form/options"
)

// Set stored whatever it was given. "abc" on an Integer() input returned nil
// and re-rendered as a number input the browser shows blank, and a time was
// written as its own wall clock instead of the target's: 14:00 UTC set on a
// Toronto field became 14:00 in Toronto. Set writes a typed value in the
// target's format, and refuses a value the target can't hold (its value type,
// its model field, or its codec), leaving the target as it was.
func TestSetWritesTheTargetsFormatAndRefusesWhatItCantHold(t *testing.T) {
	batch.RegisterUserType[TestForm]()
	integerAge := func() field.IFormFieldResolvable[TestForm] {
		return components.NewInputResolvable[TestForm]("Age").Integer()
	}
	textAge := func() field.IFormFieldResolvable[TestForm] {
		return components.NewInputResolvable[TestForm]("Age")
	}
	for name, tc := range map[string]struct {
		age     func() field.IFormFieldResolvable[TestForm]
		set     func(ctx *ctxForm.Field[TestForm]) error
		wantErr bool
		path    string
		want    string
	}{
		"text on an Integer input": {
			age:     integerAge,
			set:     func(ctx *ctxForm.Field[TestForm]) error { return ctx.Set("Age", "abc") },
			wantErr: true, path: "Age", want: "7",
		},
		"text on an int model field": {
			age:     textAge,
			set:     func(ctx *ctxForm.Field[TestForm]) error { return ctx.Set("Age", "abc") },
			wantErr: true, path: "Age", want: "7",
		},
		"a fraction on an int model field": {
			age:     textAge,
			set:     func(ctx *ctxForm.Field[TestForm]) error { return ctx.Set("Age", "1.5") },
			wantErr: true, path: "Age", want: "7",
		},
		"a number on an Integer input": {
			age:  integerAge,
			set:  func(ctx *ctxForm.Field[TestForm]) error { return ctx.Set("Age", 42) },
			path: "Age", want: "42",
		},
		"a number read with GetAs": {
			age: integerAge,
			set: func(ctx *ctxForm.Field[TestForm]) error {
				age, err := ctx.GetAs[int]("Age")
				if err != nil {
					return err
				}
				raw, err := ctx.GetRawAs[int]("Age")
				if err != nil || raw != age {
					return fmt.Errorf("GetRawAs gave %d, %v; GetAs gave %d", raw, err, age)
				}
				return ctx.Set("Age", age+1)
			},
			path: "Age", want: "8",
		},
		"an empty value on an Integer input": {
			age:  integerAge,
			set:  func(ctx *ctxForm.Field[TestForm]) error { return ctx.Set("Age", "") },
			path: "Age", want: "",
		},
		"text that isn't a time": {
			age:     integerAge,
			set:     func(ctx *ctxForm.Field[TestForm]) error { return ctx.Set("StartTime", "soon") },
			wantErr: true, path: "StartTime", want: "2026-01-15T10:30:00.000",
		},
		"a time in another zone": {
			age: integerAge,
			set: func(ctx *ctxForm.Field[TestForm]) error {
				return ctx.Set("StartTime", time.Date(2026, 1, 15, 14, 0, 0, 0, time.UTC))
			},
			path: "StartTime", want: "2026-01-15T09:00:00.000",
		},
	} {
		t.Run(name, func(t *testing.T) {
			var setErr error
			f := GetNewTestForm(driver).
				Schema(
					tc.age(),
					components.NewTimeResolvable[TestForm]("StartTime").ShowTime().Timezone("America/Toronto"),
					components.NewInputResolvable[TestForm]("Name").
						Live().
						AfterStateUpdated(func(state string, ctx *ctxForm.Field[TestForm]) (string, error) {
							setErr = tc.set(ctx)
							return state, nil
						}),
				).
				Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })

			ctx := basicEmptyCtx()
			data := url.Values{
				"Age":       {"7"},
				"StartTime": {"2026-01-15T10:30:00.000"},
				"Name":      {"changed"},
			}
			manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunLiveLifecycle("Name")
			if err != nil {
				t.Fatal(err)
			}
			if (setErr != nil) != tc.wantErr {
				t.Fatalf("Set returned %v, want an error: %t", setErr, tc.wantErr)
			}
			if got := result.FieldsMap[tc.path].GetValue(); len(got) != 1 || got[0] != tc.want {
				t.Fatalf("%s shows %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}
