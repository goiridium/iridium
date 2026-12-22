package form_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/ref"
)

// A rule that fills a struct by reflection had no typed reader: Get needs
// its type at compile time. GetValue, through ctxrules.Value, reads what
// Get reads with the type given at run time: decoded by the field it
// names, so a time is in that field's zone.
func TestGetValueReadsWhatGetReads(t *testing.T) {
	batch.RegisterUserType[TestForm]()
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	var read func(ctx *ctxform.Field[TestForm]) error
	f := GetNewTestForm(driver).
		Schema(
			fields.NewInput[TestForm]("Age").Integer(),
			fields.NewTime[TestForm]("StartTime").ShowTime().Timezone("America/Toronto"),
			fields.NewInput[TestForm]("Name").
				Live().
				AfterStateUpdated(func(state string, ctx *ctxform.Field[TestForm]) (string, error) {
					return state, read(ctx)
				}),
		).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil })

	var failure error
	read = func(ctx *ctxform.Field[TestForm]) error {
		age, err := ctxrules.Value(ctx.Rule(), "Age", reflect.TypeFor[int]())
		if err != nil || age != 7 {
			failure = errors.Join(failure, errors.New("Age"), err)
		}
		typed, err := ctx.Get(ref.Path[int]("Age"))
		if err != nil || typed != age {
			failure = errors.Join(failure, errors.New("Age differs from Get"), err)
		}
		start, err := ctxrules.Value(ctx.Rule(), "StartTime", reflect.TypeFor[time.Time]())
		if at, ok := start.(time.Time); err != nil || !ok || !at.Equal(time.Date(2026, 1, 15, 10, 30, 0, 0, toronto)) || at.Location().String() != "America/Toronto" {
			failure = errors.Join(failure, errors.New("StartTime"), err)
		}
		if _, err := ctxrules.Value(ctx.Rule(), "Age", reflect.TypeFor[struct{}]()); err == nil {
			failure = errors.Join(failure, errors.New("a struct type read without an error"))
		}
		return nil
	}

	ctx := basicEmptyCtx()
	data := url.Values{"Age": {"7"}, "StartTime": {"2026-01-15T10:30:00.000"}, "Name": {"changed"}}
	manager := newLifecycleManager[TestForm](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
	if _, err := manager.RunLiveLifecycle("Name"); err != nil {
		t.Fatal(err)
	}
	if failure != nil {
		t.Fatal(failure)
	}
}

// Value refuses a rule context that reads no typed values.
func TestValueNeedsAValueReader(t *testing.T) {
	if _, err := ctxrules.Value(nil, "Age", reflect.TypeFor[int]()); !errors.Is(err, ctxrules.ErrNoValueReader) {
		t.Fatalf("Value on a nil context: %v, want ErrNoValueReader", err)
	}
}
