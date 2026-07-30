package form_test

// Tests for indexed array/slice field binding — both the fill path (base field
// resolver extracts the nth element from a multi-value key) and the action path
// (AutoBindArrays collapses name[i] keys before the decoder runs).
//
// Covered scenarios
//   - []string slice field:    fill from encoded model, action submission
//   - [N]string fixed array:   fill from encoded model, action submission
//   - OOB index on fixed array: fill falls back to default; action value is
//     silently dropped by the decoder (go-playground/form behaviour)
//   - Absent index key:         fill falls back to default value
//   - Mixed:                    array fields alongside scalar fields

import (
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
)

// --- model types ---

type SliceModel struct {
	Id   uint
	Tags []string
	Name string
}

func (m SliceModel) GetID() uint { return m.Id }

type FixedModel struct {
	Id    uint
	Flags [3]string
	Name  string
}

func (m FixedModel) GetID() uint { return m.Id }

// --- ctx helpers ---

func sliceEmptyCtx() *ctxForm.FormSubmit[SliceModel] {
	return ctxForm.NewFormSubmitContext[SliceModel](
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
		&SliceModel{},
		enum.FormOperationCreate,
		nil,
	)
}

func fixedEmptyCtx() *ctxForm.FormSubmit[FixedModel] {
	return ctxForm.NewFormSubmitContext[FixedModel](
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
		&FixedModel{},
		enum.FormOperationCreate,
		nil,
	)
}

// TestArrayBindingFill covers the base-field-resolver index-extraction path:
// ParseTypeToValues encodes a slice/array as a single multi-value key
// ("Tags" = ["a","b"]), so a field named "Tags[1]" must find "b" by looking
// up the base key and indexing into the returned slice.
func TestArrayBindingFill(t *testing.T) {
	batch.RegisterUserType[SliceModel]()
	batch.RegisterUserType[FixedModel]()

	t.Run("slice field: resolver extracts correct element by index", func(t *testing.T) {
		f := form.NewForm[SliceModel](nil).Schema(
			components.NewInputResolvable[SliceModel, string]("Tags[0]"),
			components.NewInputResolvable[SliceModel, string]("Tags[1]"),
			components.NewInputResolvable[SliceModel, string]("Tags[2]"),
		)
		// Simulate what ParseTypeToValues produces for Tags []string{"alpha","beta","gamma"}
		data := map[string][]string{
			"Tags": {"alpha", "beta", "gamma"},
		}
		ctx := sliceEmptyCtx()
		mgr := form.NewFormLifecycleManager[SliceModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := mgr.RunLoadLifecycle()
		if err != nil {
			t.Fatalf("RunLoadLifecycle error: %v", err)
		}
		wantByName := map[string]string{
			"Tags[0]": "alpha",
			"Tags[1]": "beta",
			"Tags[2]": "gamma",
		}
		for _, field := range result.Fields {
			want, ok := wantByName[field.GetName()]
			if !ok {
				continue
			}
			vals := field.GetValue()
			if len(vals) == 0 || vals[0] != want {
				t.Errorf("field %s: want %q, got %v", field.GetName(), want, vals)
			}
		}
	})

	t.Run("fixed array field: resolver extracts correct element by index", func(t *testing.T) {
		f := form.NewForm[FixedModel](nil).Schema(
			components.NewInputResolvable[FixedModel, string]("Flags[0]"),
			components.NewInputResolvable[FixedModel, string]("Flags[1]"),
			components.NewInputResolvable[FixedModel, string]("Flags[2]"),
		)
		// ParseTypeToValues encodes [3]string the same way as []string — single key, multiple values
		data := map[string][]string{
			"Flags": {"x", "y", "z"},
		}
		ctx := fixedEmptyCtx()
		mgr := form.NewFormLifecycleManager[FixedModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := mgr.RunLoadLifecycle()
		if err != nil {
			t.Fatalf("RunLoadLifecycle error: %v", err)
		}
		wantByName := map[string]string{
			"Flags[0]": "x",
			"Flags[1]": "y",
			"Flags[2]": "z",
		}
		for _, field := range result.Fields {
			want, ok := wantByName[field.GetName()]
			if !ok {
				continue
			}
			vals := field.GetValue()
			if len(vals) == 0 || vals[0] != want {
				t.Errorf("field %s: want %q, got %v", field.GetName(), want, vals)
			}
		}
	})

	t.Run("OOB index on fixed array: falls back to default (no panic)", func(t *testing.T) {
		f := form.NewForm[FixedModel](nil).Schema(
			components.NewInputResolvable[FixedModel, string]("Flags[0]"),
			// Flags[5] exceeds [3]string capacity — resolver must not panic
			components.NewInputResolvable[FixedModel, string]("Flags[5]").
				DefaultValue("default-oob"),
		)
		data := map[string][]string{
			"Flags": {"x", "y", "z"}, // only indices 0-2 present
		}
		ctx := fixedEmptyCtx()
		mgr := form.NewFormLifecycleManager[FixedModel](f.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := mgr.RunLoadLifecycle()
		if err != nil {
			t.Fatalf("RunLoadLifecycle error: %v", err)
		}
		for _, field := range result.Fields {
			if field.GetName() == "Flags[5]" {
				if got := field.GetValue(); len(got) == 0 || got[0] != "default-oob" {
					t.Errorf("OOB field: want default-oob, got %v", got)
				}
			}
		}
	})

	t.Run("absent index key: falls back to default", func(t *testing.T) {
		f := form.NewForm[SliceModel](nil).Schema(
			components.NewInputResolvable[SliceModel, string]("Tags[0]").
				DefaultValue("fallback"),
		)
		// Data has no "Tags" key at all
		ctx := sliceEmptyCtx()
		mgr := form.NewFormLifecycleManager[SliceModel](f.Resolve(ctx), map[string][]string{}, ctx, options.NewIgnoreAllFieldValidation())
		result, err := mgr.RunLoadLifecycle()
		if err != nil {
			t.Fatalf("RunLoadLifecycle error: %v", err)
		}
		for _, field := range result.Fields {
			if field.GetName() == "Tags[0]" {
				if got := field.GetValue(); len(got) == 0 || got[0] != "fallback" {
					t.Errorf("absent key: want fallback, got %v", got)
				}
			}
		}
	})
}

// TestArrayBindingAction covers the AutoBindArrays path: the browser submits
// Tags[0]=a&Tags[1]=b, AutoBindArrays collapses them to Tags=["a","b"], and
// the decoder maps that into the model's slice/array field.
func TestArrayBindingAction(t *testing.T) {
	batch.RegisterUserType[SliceModel]()
	batch.RegisterUserType[FixedModel]()

	t.Run("slice field: submitted indexed keys decode into model slice", func(t *testing.T) {
		var captured *SliceModel
		f := form.NewForm[SliceModel](nil).
			Schema(
				components.NewInputResolvable[SliceModel, string]("Tags[0]"),
				components.NewInputResolvable[SliceModel, string]("Tags[1]"),
				components.NewInputResolvable[SliceModel, string]("Tags[2]"),
			).
			Action(func(ctx *ctxForm.FormSubmit[SliceModel]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr
				}

				captured = model
				return nil
			})

		data := map[string][]string{
			"Tags[0]": {"alpha"},
			"Tags[1]": {"beta"},
			"Tags[2]": {"gamma"},
		}
		ctx := sliceEmptyCtx()
		mgr := form.NewFormLifecycleManager[SliceModel](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
		_, err := mgr.RunActionLifecycle()
		if err != nil {
			t.Fatalf("RunActionLifecycle error: %v", err)
		}
		if captured == nil {
			t.Fatal("Action callback was not called")
		}
		want := []string{"alpha", "beta", "gamma"}
		if !reflect.DeepEqual(captured.Tags, want) {
			t.Errorf("Tags: want %v, got %v", want, captured.Tags)
		}
	})

	t.Run("fixed array field: submitted indexed keys decode into model array", func(t *testing.T) {
		var captured *FixedModel
		f := form.NewForm[FixedModel](nil).
			Schema(
				components.NewInputResolvable[FixedModel, string]("Flags[0]"),
				components.NewInputResolvable[FixedModel, string]("Flags[1]"),
				components.NewInputResolvable[FixedModel, string]("Flags[2]"),
			).
			Action(func(ctx *ctxForm.FormSubmit[FixedModel]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr
				}

				captured = model
				return nil
			})

		data := map[string][]string{
			"Flags[0]": {"x"},
			"Flags[1]": {"y"},
			"Flags[2]": {"z"},
		}
		ctx := fixedEmptyCtx()
		mgr := form.NewFormLifecycleManager[FixedModel](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
		_, err := mgr.RunActionLifecycle()
		if err != nil {
			t.Fatalf("RunActionLifecycle error: %v", err)
		}
		if captured == nil {
			t.Fatal("Action callback was not called")
		}
		want := [3]string{"x", "y", "z"}
		if captured.Flags != want {
			t.Errorf("Flags: want %v, got %v", want, captured.Flags)
		}
	})

	t.Run("OOB index on fixed array: extra element is silently dropped by decoder", func(t *testing.T) {
		var captured *FixedModel
		f := form.NewForm[FixedModel](nil).
			Schema(
				components.NewInputResolvable[FixedModel, string]("Flags[0]"),
				components.NewInputResolvable[FixedModel, string]("Flags[1]"),
				components.NewInputResolvable[FixedModel, string]("Flags[2]"),
				// Flags[5] is a developer mistake — registered but OOB for [3]string
				components.NewInputResolvable[FixedModel, string]("Flags[5]"),
			).
			Action(func(ctx *ctxForm.FormSubmit[FixedModel]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr
				}

				captured = model
				return nil
			})

		data := map[string][]string{
			"Flags[0]": {"a"},
			"Flags[1]": {"b"},
			"Flags[2]": {"c"},
			"Flags[5]": {"overflow"},
		}
		ctx := fixedEmptyCtx()
		mgr := form.NewFormLifecycleManager[FixedModel](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
		_, err := mgr.RunActionLifecycle()
		if err != nil {
			t.Fatalf("RunActionLifecycle error: %v", err)
		}
		if captured == nil {
			t.Fatal("Action callback was not called")
		}
		// Indices 0-2 bind correctly; index 5 is silently ignored by the decoder.
		want := [3]string{"a", "b", "c"}
		if captured.Flags != want {
			t.Errorf("Flags: want %v, got %v", want, captured.Flags)
		}
	})

	t.Run("array fields coexist with scalar fields in the same form", func(t *testing.T) {
		var captured *SliceModel
		f := form.NewForm[SliceModel](nil).
			Schema(
				components.NewInputResolvable[SliceModel, string]("Name"),
				components.NewInputResolvable[SliceModel, string]("Tags[0]"),
				components.NewInputResolvable[SliceModel, string]("Tags[1]"),
			).
			Action(func(ctx *ctxForm.FormSubmit[SliceModel]) error {
				model, modelErr := ctx.FormModel()
				if modelErr != nil {
					return modelErr
				}

				captured = model
				return nil
			})

		data := map[string][]string{
			"Name":    {"Alice"},
			"Tags[0]": {"go"},
			"Tags[1]": {"iridium"},
		}
		ctx := sliceEmptyCtx()
		mgr := form.NewFormLifecycleManager[SliceModel](f.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
		_, err := mgr.RunActionLifecycle()
		if err != nil {
			t.Fatalf("RunActionLifecycle error: %v", err)
		}
		if captured == nil {
			t.Fatal("Action callback was not called")
		}
		if captured.Name != "Alice" {
			t.Errorf("Name: want Alice, got %q", captured.Name)
		}
		if !reflect.DeepEqual(captured.Tags, []string{"go", "iridium"}) {
			t.Errorf("Tags: want [go iridium], got %v", captured.Tags)
		}
	})
}
