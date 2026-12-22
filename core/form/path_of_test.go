package form_test

import (
	"errors"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/ref"
)

type pathOfLine struct {
	Name string
	Qty  int
}

type pathOfOrder struct {
	ID       uint
	Customer string
	Age      int
	Lines    []pathOfLine
}

func (o pathOfOrder) GetID() uint { return o.ID }

// runPathOf runs a live request on a form whose fields each sit in a layout
// (the repeater's row fields in a grid of their own), and calls check from
// the callback of "Trigger", which sits in a section of its own, with that
// field's context.
func runPathOf(t *testing.T, check func(ctx *ctxform.Field[pathOfOrder])) {
	t.Helper()
	batch.RegisterUserType[pathOfOrder]()
	ran := false
	rows := []pathOfOrder{}
	store := slicedriver.New(&rows, nil)
	definition := form.New[pathOfOrder](store).
		Schema(
			layout.NewGrid[pathOfOrder]("Customer details").Schema(
				layout.NewFieldSet[pathOfOrder]("Who").Schema(
					fields.NewInput[pathOfOrder]("Customer"),
					fields.NewInput[pathOfOrder]("Age").Integer(),
				),
			),
			repeater.NewRepeater[pathOfOrder]("Lines").Schema(
				layout.NewGrid[pathOfOrder]("Line").Schema(
					fields.NewInput[pathOfOrder]("Name"),
					fields.NewInput[pathOfOrder]("Qty").Integer(),
				),
			),
			layout.NewFieldSet[pathOfOrder]("Actions").Schema(
				fields.NewInput[pathOfOrder]("Trigger").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxform.Field[pathOfOrder]) (string, error) {
						ran = true
						check(ctx)
						return state, nil
					}),
			),
		).
		AfterAction(func(ctx *ctxform.FormSubmit[pathOfOrder]) error { return nil })
	ctx := ctxform.NewFormSubmitContext[pathOfOrder](
		httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(),
		&pathOfOrder{}, enum.FormOperationCreate, store,
	)
	data := url.Values{
		"Customer":      {"Ada"},
		"Age":           {"36"},
		"Lines[0].Name": {"Bolt"},
		"Lines[0].Qty":  {"4"},
		"Lines[1].Name": {"Nut"},
		"Lines[1].Qty":  {"9"},
		"Trigger":       {"go"},
	}
	manager := newLifecycleManager[pathOfOrder](definition.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
	if _, err := manager.RunLiveLifecycle("Trigger"); err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Fatal("Trigger's AfterStateUpdated didn't run")
	}
}

// A field inside a layout could only be reached by a path naming the layout
// ("../Customer details/Who/Age"), so code that knows the model but not the
// form's layout (a rule that fills a struct, say) couldn't read it. PathOf
// finds a field by its data path, whatever layouts it sits in, and returns
// the path Get, GetValue and Set take.
func TestPathOfFindsAFieldByItsDataPathThroughLayouts(t *testing.T) {
	var failure error
	fail := func(err error) { failure = errors.Join(failure, err) }
	runPathOf(t, func(ctx *ctxform.Field[pathOfOrder]) {
		for dataPath, want := range map[string]string{
			"Customer":      "Ada",
			"Age":           "36",
			"Lines[0].Name": "Bolt",
			"Lines[1].Qty":  "9",
			"Trigger":       "go",
		} {
			path, err := ctx.PathOf(dataPath)
			if err != nil {
				fail(errors.New("PathOf(" + dataPath + "): " + err.Error()))
				continue
			}
			if got, err := ctx.Raw().Get(ref.Path[string](path)); err != nil || got != want {
				fail(errors.New("Get(" + path + ") for " + dataPath + " = " + got + ", want " + want))
			}
		}

		// A rule reaches it through ctxrules, and reads typed values.
		path, err := ctxrules.PathOf(ctx.Rule(), "Lines[1].Qty")
		if err != nil {
			fail(err)
			return
		}
		if qty, err := ctxrules.Value(ctx.Rule(), path, reflect.TypeFor[int]()); err != nil || qty != 9 {
			fail(errors.New("Value(Lines[1].Qty) is not 9"))
		}
		if err := ctx.Set(ref.Path[int](path), 12); err != nil {
			fail(err)
		} else if got, _ := ctx.Raw().Get(ref.Path[string](path)); got != "12" {
			fail(errors.New("Set through PathOf's path wrote " + got))
		}
	})
	if failure != nil {
		t.Fatal(failure)
	}
}

// PathOf answers ErrNoField, without asserting, for a data path the form has
// no field at: a model field the form doesn't edit, a row that doesn't
// exist, or the name of a layout, which holds no value.
func TestPathOfReportsErrNoFieldWithoutAsserting(t *testing.T) {
	var failure error
	runPathOf(t, func(ctx *ctxform.Field[pathOfOrder]) {
		for _, dataPath := range []string{"ID", "Lines[5].Name", "Customer details", "Who", "Customer details::Who", "Nope"} {
			path, err := ctx.PathOf(dataPath)
			if !errors.Is(err, ctxform.ErrNoField) || !errors.Is(err, ctxrules.ErrNoField) {
				failure = errors.Join(failure, errors.New("PathOf("+dataPath+") = "+path+", want ErrNoField"))
			}
		}
	})
	if failure != nil {
		t.Fatal(failure)
	}
}

// The error of a Get that leads nowhere had no value to test for, so a
// caller had to match its message. In production, where a mistyped path
// only logs its assertion, the error wraps ErrNoField, as does that of a
// repeater row that doesn't exist.
func TestGetToNoFieldWrapsErrNoField(t *testing.T) {
	withoutInternalAsserts(t)
	var failure error
	runPathOf(t, func(ctx *ctxform.Field[pathOfOrder]) {
		for _, path := range []string{"../Nope", "../Lines/[5]/Line/Name"} {
			if _, err := ctx.Raw().Get(ref.Path[string](path)); !errors.Is(err, ctxform.ErrNoField) {
				failure = errors.Join(failure, errors.New("Get("+path+"): "+errString(err)+", want ErrNoField"))
			}
		}
	})
	if failure != nil {
		t.Fatal(failure)
	}
}

// PathOf refuses a rule context that can't find fields.
func TestPathOfNeedsAPathFinder(t *testing.T) {
	if _, err := ctxrules.PathOf(nil, "Age"); !errors.Is(err, ctxrules.ErrNoPathFinder) {
		t.Fatalf("PathOf on a nil context: %v, want ErrNoPathFinder", err)
	}
}

func errString(err error) string {
	if err == nil {
		return "nil"
	}
	return err.Error()
}
