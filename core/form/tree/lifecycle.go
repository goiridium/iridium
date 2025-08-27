package tree

import (
	"net/url"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
)

// FormLifecycleHooks defines all form-level lifecycle hooks
type FormLifecycleHooks[T any] struct {
	// Data preparation
	MutateFormDataBeforeFill func(data url.Values, ctx *context.FormSubmitContext[T]) error

	// Post-fill hooks
	AfterFill func(ctx *context.FormSubmitContext[T]) error

	// Pre-validation hooks
	MutateFormDataBeforeValidation func(data url.Values, ctx *context.FormSubmitContext[T]) error
	PrepareForValidation           func(ctx *context.FormSubmitContext[T]) error

	// Post-validation hooks
	AfterValidation func(isValid bool, ctx *context.FormSubmitContext[T]) error

	// Pre-save hooks
	MutateFormDataBeforeSave func(data url.Values, ctx *context.FormSubmitContext[T]) error
	BeforeSave               func(data url.Values, ctx *context.FormSubmitContext[T]) error

	// Post-save hooks
	AfterSave func(data url.Values, ctx *context.FormSubmitContext[T]) error
}

// FieldLifecycleHooks defines per-field lifecycle hooks
// type FieldLifecycleHooks[T any] interface {
//	// Hydration hooks
//	AfterStateHydrated(state []string, ctx *context.FieldContext[T]) ([]string, error)
//
//	// LiveBool update hooks
//	AfterStateUpdated(state []string, ctx *context.FieldContext[T]) ([]string, error)
//
//	// Validation preparation hooks
//	//MutateStateForValidation(state []string, ctx *context.FieldContext[T]) ([]string, error)
//	//BeforeStateDehydrated(state []string, ctx *context.FieldContext[T]) ([]string, error)
//
//	// Dehydration hooks
//	//DehydrateStateForValidation(state []string, ctx *context.FieldContext[T]) ([]string, error)
//	AfterStateDehydrated(state []string, ctx *context.FieldContext[T]) ([]string, error)
// }

// FormLifecycleManager orchestrates the entire form lifecycle
type FormLifecycleManager[T any] struct {
	FormHooks       FormLifecycleHooks[T]
	FieldHooks      map[string]*FormNode[context.FieldContext[T]]
	Data            url.Values
	FormCtx         *context.FormSubmitContext[T]
	FieldCtxBuilder func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T]
}

func NewFormLifecycleManager[T any](
	formHooks FormLifecycleHooks[T],
	fieldHooks map[string]*FormNode[context.FieldContext[T]],
	data url.Values,
) *FormLifecycleManager[T] {
	return &FormLifecycleManager[T]{
		FormHooks:  formHooks,
		FieldHooks: fieldHooks,
		Data:       data,
	}
}

// RunFillLifecycle executes the complete fill lifecycle
func (flm *FormLifecycleManager[T]) RunFillLifecycle() error {
	// 1. Mutate form data before fill
	if flm.FormHooks.MutateFormDataBeforeFill != nil {

		if err := flm.FormHooks.MutateFormDataBeforeFill(flm.Data, flm.FormCtx); err != nil {
			return err
		}
	}

	// 2. Fill form with data (this would interact with your existing FormTree.Resolve)
	// This is where you'd call your existing fill logic

	// 3. Run afterStateHydrated for each field
	for path, hook := range flm.FieldHooks {
		if hook != nil {
			currentState := flm.Data[path]
			fn := hook.ResolvableField.GetAfterStateHydrated()
			if fn == nil {
				panic("Nil function")
			}
			fieldContext := flm.FieldCtxBuilder(hook)
			if fieldContext == nil {
				panic("Nil field context")
			}
			newState, err := fn(currentState, fieldContext)
			if err != nil {
				return err
			}
			flm.Data[path] = newState
		}
	}

	// 4. After fill hook
	if flm.FormHooks.AfterFill != nil {
		if err := flm.FormHooks.AfterFill(flm.FormCtx); err != nil {
			return err
		}
	}

	return nil
}

// RunValidationLifecycle executes the complete validation lifecycle
func (flm *FormLifecycleManager[T]) RunValidationLifecycle() (bool, error) {
	// 1. Mutate form data before validation
	if flm.FormHooks.MutateFormDataBeforeValidation != nil {
		if err := flm.FormHooks.MutateFormDataBeforeValidation(flm.Data, flm.FormCtx); err != nil {
			return false, err
		}
	}

	// 2. Prepare for validation
	if flm.FormHooks.PrepareForValidation != nil {
		if err := flm.FormHooks.PrepareForValidation(flm.FormCtx); err != nil {
			return false, err
		}
	}

	// 3. Run per-field validation preparation hooks
	for path, hooks := range flm.FieldHooks {
		if hooks != nil {
			currentState := flm.Data[path]

			// Mutate state for validation
			// newState, err := hooks.MutateStateForValidation(currentState, flm.Context)
			// if err != nil {
			//	return false, err
			// }
			// flm.Data[path] = newState

			// Before state dehydrated
			// newState, err = hooks.BeforeStateDehydrated(newState, flm.Context)
			// if err != nil {
			//	return false, err
			// }
			flm.Data[path] = currentState
		}
	}

	// 4. Run actual validation (integrate with your existing validation logic)
	isValid := true // Replace with your actual validation

	// 5. Run per-field dehydration hooks
	// for path, hooks := range flm.FieldHooks {
	//	if hooks != nil {
	//		currentState := flm.Data[path]
	//
	//		//// Dehydrate state for validation
	//		//newState, err := hooks.DehydrateStateForValidation(currentState, flm.Context)
	//		//if err != nil {
	//		//	return false, err
	//		//}
	//		//flm.Data[path] = newState
	//
	//		// After state dehydrated
	//		newState, err := hooks.ResolvableField.AfterStateDehydrated(currentState, flm.FieldCtxBuilder(hooks))
	//		if err != nil {
	//			return false, err
	//		}
	//		flm.Data[path] = newState
	//	}
	// }

	// // 6. After validation hook
	// if flm.FormHooks.AfterValidation != nil {
	//	if err := flm.FormHooks.AfterValidation(isValid, flm.FormCtx); err != nil {
	//		return false, err
	//	}
	// }

	return isValid, nil
}

// RunSaveLifecycle executes the complete save lifecycle
func (flm *FormLifecycleManager[T]) RunBeforeActionLifecycle() error {
	// 1. Mutate form data before save
	if flm.FormHooks.MutateFormDataBeforeSave != nil {
		if err := flm.FormHooks.MutateFormDataBeforeSave(flm.Data, flm.FormCtx); err != nil {
			return err
		}
	}

	// 2. Before save hook
	if flm.FormHooks.BeforeSave != nil {
		if err := flm.FormHooks.BeforeSave(flm.Data, flm.FormCtx); err != nil {
			return err
		}
	}
	return nil
}

func (flm *FormLifecycleManager[T]) RunAfterActionLifecycle() error {
	if flm.FormHooks.AfterSave != nil {
		if err := flm.FormHooks.AfterSave(flm.Data, flm.FormCtx); err != nil {
			return err
		}
	}

	return nil
}

// HandleStateUpdate handles live field updates (for reactive/live fields)
func (flm *FormLifecycleManager[T]) HandleStateUpdate(fieldPath string) error {
	currentState := flm.Data[fieldPath]
	if hooks, exists := flm.FieldHooks[fieldPath]; exists && hooks != nil {
		logger.Warn("Handling state update for field: %s", fieldPath)
		logger.Warn("Current value: %s", hooks.ResolvableField.GetKey())

		hookfn := hooks.ResolvableField.GetAfterStateUpdated()
		if hookfn == nil {
			panic("Nil function")
		}
		updatedState, err := hookfn(currentState, flm.FieldCtxBuilder(hooks))
		if err != nil {
			logger.Assert("Error handling state update for field: %s", fieldPath)
			return err
		}
		flm.Data[fieldPath] = updatedState
	} else {
		flm.Data[fieldPath] = currentState
	}
	return nil
}
