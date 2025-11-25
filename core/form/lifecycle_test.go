package form_test

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
)

type TestForm struct {
	Name string
	Age  int
}

func TestRunFillLifecycle(t *testing.T) {
	batch.RegisterUserType[TestForm]()
	t.Run("test happy path fill cycle", func(t *testing.T) {
		f := form.NewForm[TestForm]("test").
			Schema(
				components.NewInputResolvable[TestForm]("name"),
				components.NewInputResolvable[TestForm]("age"),
			)

		data := map[string][]string{
			"name": {"Joe"},
			"age":  {"22"},
		}
		ctx := context.NewFormSubmitContext[TestForm](
			httptest.NewRequest("GET", "/", nil),
			httptest.NewRecorder(),
			&TestForm{Name: "Joe", Age: 10},
			enum.FormOperationCreate,
		)
		manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
		result, err := manager.RunFillLifecycle()
		if err != nil {
			t.Error(err)
		}
		ValidateResult(t, result, map[string]FormFieldResult{
			"name": {Name: "name", Value: []string{"Joe"}, Length: 1},
			"age":  {Name: "age", Value: []string{"22"}, Length: 1},
		})
	})

	t.Run("mutate form data before fill", func(t *testing.T) {
		t.Run("test mutate form data before fill", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(
					components.NewInputResolvable[TestForm]("name"),
					components.NewInputResolvable[TestForm]("age"),
				).
				MutateFormDataBeforeFill(func(data url.Values, ctx *context.FormSubmitContext[TestForm]) error {
					data.Set("name", "Harry")
					return nil
				})

			data := map[string][]string{
				"name": {"Joe"},
				"age":  {"22"},
			}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{Name: "Joe", Age: 10},
				enum.FormOperationCreate,
			)
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFillLifecycle()
			if err != nil {
				t.Error(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"Harry"}, Length: 1},
				"age":  {Name: "age", Value: []string{"22"}, Length: 1},
			})
		})

		t.Run("test returns error if mutate form data before fill has issue", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(
					components.NewInputResolvable[TestForm]("name"),
					components.NewInputResolvable[TestForm]("age"),
				).
				MutateFormDataBeforeFill(func(data url.Values, ctx *context.FormSubmitContext[TestForm]) error {
					return errors.New("error")
				})

			data := map[string][]string{
				"name": {"Joe"},
				"age":  {"22"},
			}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{Name: "Joe", Age: 10},
				enum.FormOperationCreate,
			)
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFillLifecycle()
			if err == nil {
				t.Error(err)
			}
			if result != nil {
				t.Errorf("Expected nil result, got %v", result)
			}
		})
	})

	t.Run("test after state hydrated", func(t *testing.T) {
		t.Run("happy path", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(
					components.NewInputResolvable[TestForm]("name").
						AfterStateHydrated(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
							return []string{"Harry"}, nil
						}),
					components.NewInputResolvable[TestForm]("age").
						AfterStateHydrated(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
							return []string{state[0] + "-post-fixed"}, nil
						}),
				)

			data := map[string][]string{
				"name": {"Joe"},
				"age":  {"22"},
			}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{Name: "Joe", Age: 10},
				enum.FormOperationCreate,
			)
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFillLifecycle()
			if err != nil {
				t.Error(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"Harry"}, Length: 1},
				"age":  {Name: "age", Value: []string{"22-post-fixed"}, Length: 1},
			})
		})

		t.Run("test returning multiple values", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(
					components.NewInputResolvable[TestForm]("name").
						AfterStateHydrated(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
							return []string{"Harry", "Harry"}, nil
						}),
				)
			data := map[string][]string{
				"name": {"Joe"},
			}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{Name: "Joe", Age: 10},
				enum.FormOperationCreate,
			)
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFillLifecycle()
			if err != nil {
				t.Error(err)
			}
			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"Harry", "Harry"}, Length: 2},
			})
		})

		t.Run("test returning value and err", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(
					components.NewInputResolvable[TestForm]("name").
						AfterStateHydrated(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
							return []string{"Harry"}, errors.New("error")
						}),
				)
			data := map[string][]string{
				"name": {"Joe"},
			}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{Name: "Joe", Age: 10},
				enum.FormOperationCreate,
			)
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFillLifecycle()
			if err == nil {
				t.Error(err)
			}
			if result != nil {
				t.Errorf("Expected nil result, got %v", result)
			}
		})

		t.Run("test nested method", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(
					layout.NewCardResolvable[TestForm]("card-1").
						Schema(
							layout.NewCardResolvable[TestForm]("card-2").
								Schema(
									layout.NewCardResolvable[TestForm]("card-3").
										Schema(
											layout.NewCardResolvable[TestForm]("card-4").
												Schema(
													components.NewInputResolvable[TestForm]("name").
														AfterStateHydrated(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
															return []string{"Harry"}, nil
														}),
												),
										),
								),
						),
				)
			data := map[string][]string{
				"card-1+card-2+card-3+card-4+name": {"Joe"},
			}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{Name: "Joe", Age: 10},
				enum.FormOperationCreate,
			)
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFillLifecycle()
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
			f := form.NewForm[TestForm]("test").
				Schema().
				AfterFill(func(ctx *context.FormSubmitContext[TestForm]) error {
					x += 1
					return nil
				})

			data := map[string][]string{}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{Name: "Joe", Age: 10},
				enum.FormOperationCreate,
			)
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFillLifecycle()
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
	})
}

func TestRunValidationLifecycle(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	// 1. Test MutateFormDataBeforeValidation
	t.Run("MutateFormDataBeforeValidation", func(t *testing.T) {
		t.Run("modifies data before validation", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(
					components.NewInputResolvable[TestForm]("name"),
				).
				MutateFormDataBeforeValidation(func(data url.Values, ctx *context.FormSubmitContext[TestForm]) error {
					data.Set("name", "ModifiedName")
					return nil
				})

			data := map[string][]string{"name": {"Original"}}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{},
				enum.FormOperationCreate,
			)

			// We use IgnoreAllFieldValidation to focus purely on data mutation flow
			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFormParsingLifecycle()
			if err != nil {
				t.Fatal(err)
			}

			ValidateResult(t, result, map[string]FormFieldResult{
				"name": {Name: "name", Value: []string{"ModifiedName"}, Length: 1},
			})
		})

		t.Run("returns error stops execution", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(components.NewInputResolvable[TestForm]("name")).
				MutateFormDataBeforeValidation(func(data url.Values, ctx *context.FormSubmitContext[TestForm]) error {
					return errors.New("block validation")
				})

			data := map[string][]string{"name": {"Original"}}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{},
				enum.FormOperationCreate,
			)

			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			result, err := manager.RunFormParsingLifecycle()

			if err == nil {
				t.Error("Expected error, got nil")
			}
			if result != nil {
				t.Error("Expected nil result on error")
			}
		})
	})

	// 2. Test PrepareForValidation
	t.Run("PrepareForValidation", func(t *testing.T) {
		t.Run("runs before field hooks", func(t *testing.T) {
			hookRan := false
			f := form.NewForm[TestForm]("test").
				Schema(components.NewInputResolvable[TestForm]("name")).
				PrepareForValidation(func(ctx *context.FormSubmitContext[TestForm]) error {
					hookRan = true
					return nil
				})

			data := map[string][]string{"name": {"Joe"}}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{},
				enum.FormOperationCreate,
			)

			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			_, err := manager.RunFormParsingLifecycle()
			if err != nil {
				t.Fatal(err)
			}

			if !hookRan {
				t.Error("Expected PrepareForValidation hook to run")
			}
		})

		t.Run("error stops execution", func(t *testing.T) {
			f := form.NewForm[TestForm]("test").
				Schema(components.NewInputResolvable[TestForm]("name")).
				PrepareForValidation(func(ctx *context.FormSubmitContext[TestForm]) error {
					return errors.New("prepare failed")
				})

			data := map[string][]string{"name": {"Joe"}}
			ctx := context.NewFormSubmitContext[TestForm](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&TestForm{},
				enum.FormOperationCreate,
			)

			manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
			_, err := manager.RunFormParsingLifecycle()
			if err == nil {
				t.Error("Expected error from PrepareForValidation")
			}
		})
	})

	// 3. Test Field Level Hooks (MutateStateForValidation & BeforeStateDehydrated)
	// Note: This assumes components.InputResolvable supports these fluent methods.
	//t.Run("Field Level Hooks", func(t *testing.T) {
	//	t.Run("sequences hooks correctly", func(t *testing.T) {
	//		f := form.NewForm[TestForm]("test").
	//			Schema(
	//				components.NewInputResolvable[TestForm]("name").
	//					MutateStateForValidation(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
	//						if len(state) > 0 {
	//							return []string{state[0] + "-mutated"}, nil
	//						}
	//						return state, nil
	//					}).
	//					BeforeStateDehydrated(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
	//						if len(state) > 0 {
	//							return []string{state[0] + "-dehydrated"}, nil
	//						}
	//						return state, nil
	//					}),
	//			)
	//
	//		data := map[string][]string{"name": {"start"}}
	//		ctx := context.NewFormSubmitContext[TestForm](
	//			httptest.NewRequest("GET", "/", nil),
	//			httptest.NewRecorder(),
	//			&TestForm{},
	//			enum.FormOperationCreate,
	//		)
	//
	//		manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
	//		result, err := manager.RunFormParsingLifecycle()
	//		if err != nil {
	//			t.Fatal(err)
	//		}
	//
	//		// Expect: start -> start-mutated -> start-mutated-dehydrated
	//		ValidateResult(t, result, map[string]FormFieldResult{
	//			"name": {Name: "name", Value: []string{"start-mutated-dehydrated"}, Length: 1},
	//		})
	//	})
	//
	//	t.Run("MutateStateForValidation error stops flow", func(t *testing.T) {
	//		f := form.NewForm[TestForm]("test").
	//			Schema(
	//				components.NewInputResolvable[TestForm]("name").
	//					MutateStateForValidation(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
	//						return nil, errors.New("mutation error")
	//					}),
	//			)
	//
	//		data := map[string][]string{"name": {"start"}}
	//		ctx := context.NewFormSubmitContext[TestForm](
	//			httptest.NewRequest("GET", "/", nil),
	//			httptest.NewRecorder(),
	//			&TestForm{},
	//			enum.FormOperationCreate,
	//		)
	//
	//		manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
	//		_, err := manager.RunFormParsingLifecycle()
	//		if err == nil {
	//			t.Error("Expected error from MutateStateForValidation")
	//		}
	//	})
	//})
	//
	//// 4. Test AfterValidation & AfterStateDehydrated
	//t.Run("Post Validation Hooks", func(t *testing.T) {
	//	t.Run("AfterValidation receives result", func(t *testing.T) {
	//		var capturedValid bool
	//		f := form.NewForm[TestForm]("test").
	//			Schema(components.NewInputResolvable[TestForm]("name")).
	//			AfterValidation(func(isValid bool, ctx *context.FormSubmitContext[TestForm]) error {
	//				capturedValid = isValid
	//				return nil
	//			})
	//
	//		data := map[string][]string{"name": {"Joe"}}
	//		ctx := context.NewFormSubmitContext[TestForm](
	//			httptest.NewRequest("GET", "/", nil),
	//			httptest.NewRecorder(),
	//			&TestForm{},
	//			enum.FormOperationCreate,
	//		)
	//
	//		// With IgnoreAllFieldValidation, isValid should be true
	//		manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
	//		_, err := manager.RunFormParsingLifecycle()
	//		if err != nil {
	//			t.Fatal(err)
	//		}
	//		if !capturedValid {
	//			t.Error("Expected valid result in AfterValidation hook")
	//		}
	//	})
	//
	//	t.Run("AfterStateDehydrated runs", func(t *testing.T) {
	//		// Note: AfterStateDehydrated runs AFTER resolution. It modifies the manager's data
	//		// but usually doesn't change the Result struct which was created in step 4.
	//		// This test ensures the hook executes without error.
	//		hookRun := false
	//		f := form.NewForm[TestForm]("test").
	//			Schema(
	//				components.NewInputResolvable[TestForm]("name").
	//					AfterStateDehydrated(func(state []string, ctx *context.FieldContext[TestForm]) ([]string, error) {
	//						hookRun = true
	//						return []string{"final-touch"}, nil
	//					}),
	//			)
	//
	//		data := map[string][]string{"name": {"Joe"}}
	//		ctx := context.NewFormSubmitContext[TestForm](
	//			httptest.NewRequest("GET", "/", nil),
	//			httptest.NewRecorder(),
	//			&TestForm{},
	//			enum.FormOperationCreate,
	//		)
	//
	//		manager := form.NewFormLifecycleManager[TestForm](f, data, ctx, options.NewIgnoreAllFieldValidation())
	//		_, err := manager.RunFormParsingLifecycle()
	//		if err != nil {
	//			t.Fatal(err)
	//		}
	//		if !hookRun {
	//			t.Error("Expected AfterStateDehydrated to run")
	//		}
	//	})
	//})
}

type FormFieldResult struct {
	Value  []string
	Length int
	Name   string
}

func ValidateResult(t *testing.T, result *field.FormResolutionResult, expected map[string]FormFieldResult) {
	if !result.AllValidationPassed {
		t.Errorf("Expected all fields to be valid")
	}
	if len(result.FieldsMap) != len(expected) {
		t.Errorf("Expected %d fields, got %d", len(expected), len(result.Fields))
	}
	for _, f := range result.Fields {
		fmt.Println(f.GetName(), f.GetValue())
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
