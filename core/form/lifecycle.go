package form

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
)

// FormLifecycleHooks defines all form-level lifecycle hooks. These hooks run sequentially and failures short-circuit the lifecycle.
// For example, your form's Action hook will never run if validation failed or any prior hooks returned errors.
// Not all hooks run on each request. A `save` or `action` request will run them all, but a `Live` request skips all action hooks
// instead just running the Fill & Validation hooks.
type FormLifecycleHooks[T any] struct {
	// Data Hooks //
	// DataSource is an optional callback that will provide an inital source of values for the form parsing.
	// For example, when on an edit page, we need to provide some values to populate the values of our form by reading a model via a driver.
	// On a create page, we'd end up setting this to an empty set of url.Values since all fields should be null (baring any defaults the user set which is handled elsewhere)
	DataSource func(ctx *context.FormSubmitContext[T]) (url.Values, error)

	// Validation Hooks //
	// MutateFormDataBeforeValidation allows users to change the current values apart of the form's submission before they are validated
	MutateFormDataBeforeValidation func(data url.Values, ctx *context.FormSubmitContext[T]) error
	// AfterValidation is a hook that allows users to take an action after validating their form. It also passes a bool indicating if all fields' validation passed
	AfterValidation func(isValid bool, ctx *context.FormSubmitContext[T]) error

	// Fill Hooks //
	// MutateFormDataBeforeFill allows users to change the current values apart of the form submission prior to validation & hydrating each field's values
	MutateFormDataBeforeFill func(data url.Values, ctx *context.FormSubmitContext[T]) error
	// AfterFill is a hook that allows users to take an action after all form fields have had their values inserted
	AfterFill func(ctx *context.FormSubmitContext[T]) error

	// Action Hooks //
	// BeforeAction is a hook that runs before running the form's Action callback.
	BeforeAction func(model *T, ctx *context.FormSubmitContext[T]) error
	// Action is the core action of the form after fields have been filled, validation has passed, and a type was generated from the form's values.
	// Generally, this would be where users save the generated type to their database, but they can do anything they want.
	Action func(model *T, ctx *context.FormSubmitContext[T]) error
	// AfterAction is a simple hook that runs after the form's Action has completed successfully.
	AfterAction func(model *T, ctx *context.FormSubmitContext[T]) error
}

func NewFormLifecycleHooks[T any](driver driver.IDriver[T]) FormLifecycleHooks[T] {
	return FormLifecycleHooks[T]{
		DataSource: func(ctx *context.FormSubmitContext[T]) (url.Values, error) {
			if ctx.Model == nil {
				return url.Values{}, errors.New("model is nil")
			}
			data, err := ParseTypeToValues[T](*ctx.Model)
			if err != nil {
				return url.Values{}, err
			}
			return data, nil
		},
		Action: func(model *T, ctx *context.FormSubmitContext[T]) error {
			_, err := driver.Upsert(model)
			if err != nil {
				return err
			}
			return nil
		},
	}
}

// Optional field-level validation/dehydration hooks (implemented by fields that need them).
type fieldWithMutateStateForValidation[T any] interface {
	GetMutateStateForValidation() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
}
type fieldWithBeforeStateDehydrated[T any] interface {
	GetBeforeStateDehydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
}
type fieldWithAfterStateDehydrated[T any] interface {
	GetAfterStateDehydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
}

// FormLifecycleManager orchestrates the entire form lifecycle
type FormLifecycleManager[T any] struct {
	Form              *FormRoot[T]
	FlatForm          map[string]*FormNode[T]
	FormHooks         FormLifecycleHooks[T]
	Data              url.Values
	ValidationOptions *options.FieldValidation
	FormCtx           *context.FormSubmitContext[T]
}

func NewFormLifecycleManager[T any](
	definition *FormDefinition[T],
	data url.Values,
	formSubmitContext *context.FormSubmitContext[T],
	validationOptions *options.FieldValidation,
) *FormLifecycleManager[T] {
	f := NewFormTree[T](definition.FieldsArr)
	return &FormLifecycleManager[T]{
		Form:              f,
		FlatForm:          f.FlattenNodes(),
		FormHooks:         definition.FormHooksArr,
		Data:              data,
		FormCtx:           formSubmitContext,
		ValidationOptions: validationOptions,
	}
}

func (flm *FormLifecycleManager[T]) RunActionLifecycle() (*field.FormResolutionResult, error) {
	// Run Validation Lifecycle
	results, err := flm.RunFormParsingLifecycle()
	if err != nil {
		return results, err
	}
	// Fail out if any of the form's validation didn't pass...
	if !results.AllValidationPassed {
		return results, nil
	}

	// Now parse the form to a defined model from our resolution and provide that to the hooks
	parsedForm := ParseFormToGorilla(flm.Data)
	model, err := FormValuesToType[T](parsedForm)
	if err != nil {
		logger.Error("Gorilla could not properly parse your form with values %v. "+
			"Do you have strict enough validation rules set for your fields? "+
			"The user entered value(s) that passed validation yet couldn't bind to model %s. Error:", parsedForm, reflect.TypeFor[T]().Name(), err)
		return results, err
	}

	// Before save hook
	if flm.FormHooks.BeforeAction != nil {
		if err := flm.FormHooks.BeforeAction(model, flm.FormCtx); err != nil {
			return nil, err
		}
	}

	// Run the action callback (often a save to DB operation)
	if flm.FormHooks.Action == nil {
		logger.Assert("No action callback defined for your form. You need to define this!")
		return results, nil
	}
	err = flm.FormHooks.Action(model, flm.FormCtx)
	if err != nil {
		logger.Assert("Failed action callback for form!")
		return results, err
	}

	if flm.FormHooks.AfterAction != nil {
		if err := flm.FormHooks.AfterAction(model, flm.FormCtx); err != nil {
			return nil, err
		}
	}

	return results, err
}

// RunFormParsingLifecycle executes the complete validation lifecycle
func (flm *FormLifecycleManager[T]) RunFormParsingLifecycle() (*field.FormResolutionResult, error) {
	// Mutate form data before validation
	if flm.FormHooks.MutateFormDataBeforeValidation != nil {
		if err := flm.FormHooks.MutateFormDataBeforeValidation(flm.Data, flm.FormCtx); err != nil {
			return nil, err
		}
	}

	// Per-field validation preparation hooks (optional)
	for path, node := range flm.FlatForm {
		if node == nil {
			continue
		}
		currentState := flm.Data[path]
		fieldCtx := flm.CreateFieldLevelContext(node)
		if fieldCtx == nil {
			logger.Assert("Nil field context")
			return nil, errors.New("nil field context")
		}

		// Mutate state for validation (if implemented)
		if fv, ok := node.ResolvableField.(fieldWithMutateStateForValidation[T]); ok {
			if fn := fv.GetMutateStateForValidation(); fn != nil {
				newState, err := fn(currentState, fieldCtx)
				if err != nil {
					return nil, err
				}
				flm.Data[path] = newState
				currentState = newState
			}
		}
	}

	// Resolve to compute concretes + aggregate validation result
	results, err := flm.RunFillLifecycle()
	if err != nil {
		return nil, err
	}
	isValid := results.AllValidationPassed

	// After state dehydrated (optional, representational only)
	for path, node := range flm.FlatForm {
		if node == nil {
			continue
		}
		fieldCtx := flm.CreateFieldLevelContext(node)
		if fieldCtx == nil {
			panic("Nil field context")
		}
		if ad, ok := node.ResolvableField.(fieldWithAfterStateDehydrated[T]); ok {
			if fn := ad.GetAfterStateDehydrated(); fn != nil {
				currentState := flm.Data[path]
				newState, err := fn(currentState, fieldCtx)
				if err != nil {
					return nil, err
				}
				flm.Data[path] = newState
			}
		}
	}

	// After validation hook
	if flm.FormHooks.AfterValidation != nil {
		if err := flm.FormHooks.AfterValidation(isValid, flm.FormCtx); err != nil {
			return nil, err
		}
	}

	return results, err
}

// RunFillLifecycle executes the complete fill lifecycle
func (flm *FormLifecycleManager[T]) RunFillLifecycle() (*field.FormResolutionResult, error) {
	// Mutate form data before fill
	if flm.FormHooks.MutateFormDataBeforeFill != nil {
		if err := flm.FormHooks.MutateFormDataBeforeFill(flm.Data, flm.FormCtx); err != nil {
			return nil, err
		}
	}

	// Run afterStateHydrated for each field
	for path, node := range flm.FlatForm {
		if node != nil {
			currentState := flm.Data[path]
			fn := node.ResolvableField.GetAfterStateHydrated()
			if fn != nil {
				fieldContext := flm.CreateFieldLevelContext(node)
				if fieldContext == nil {
					panic("Nil field context")
				}
				newState, err := fn(currentState, fieldContext)
				if err != nil {
					return nil, err
				}
				flm.Data[path] = newState
			}
		}
	}

	// Resolve the form
	results, err := flm.ResolveForm()

	// After fill hook
	if flm.FormHooks.AfterFill != nil {
		if err := flm.FormHooks.AfterFill(flm.FormCtx); err != nil {
			return nil, err
		}
	}

	return results, err
}

// ResolveTarget allows the form to resolve a single targeted field. This is useful for working with targeted parts of your form
// where the form does not require a full resolution. For example, resolving your file_upload resolvable component
// to handle file uploads.
func (flm *FormLifecycleManager[T]) ResolveTarget(name string) (field.IFormField, error) {
	targetedFieldNode, ok := flm.FlatForm[name]
	if !ok {
		return nil, errors.New(fmt.Sprintf("Unable to resolved targeted field %s apart of the current form", name))
	}
	fctx := flm.CreateFieldLevelContext(targetedFieldNode)
	resolved, failedValidation := targetedFieldNode.Resolve(fctx)
	if failedValidation {
		return nil, errors.New(fmt.Sprintf("The targeted field %s failed its validation checks", name))
	}
	return resolved, nil
}

// HandleStateUpdate handles live field updates (for reactive/live fields)
func (flm *FormLifecycleManager[T]) HandleStateUpdate(fieldPath string) (*field.FormResolutionResult, error) {
	currentState := flm.Data[fieldPath]
	if node, exists := flm.FlatForm[fieldPath]; exists && node != nil {
		// Perform a check whether this node's field is actually ALLOWED to run a live callback (if field is disabled, not allowed for example).
		if !node.ResolvableField.CanRunLiveCallback(flm.CreateFieldLevelContext(node)) {
			return nil, errors.New("Cannot run live callback for field: " + fieldPath)
		}

		hookfn := node.ResolvableField.GetAfterStateUpdated()
		if hookfn == nil {
			flm.Data[fieldPath] = currentState
			return nil, nil
		}
		updatedState, err := hookfn(currentState, flm.CreateFieldLevelContext(node))
		if err != nil {
			return nil, errors.New("Error running after state updated hook for field: " + fieldPath + err.Error())
		}
		flm.Data[fieldPath] = updatedState
	} else {
		return nil, errors.New("Could not find field: " + fieldPath)
	}

	results, err := flm.ResolveForm()
	return results, err
}

// Context
func (flm *FormLifecycleManager[T]) CreateFieldLevelContext(node *FormNode[T]) *context.FieldContext[T] {
	// Create a context factory that can be used recursively for chained AfterStateUpdated calls.

	requiresValidation := flm.ValidationOptions.RequiresValidation(node.FullPath)
	return &context.FieldContext[T]{
		FormSubmitContext: *flm.FormCtx,
		Set: func(path string, value string) error {
			targetNode, err := node.GetNode(path)
			if err != nil {
				return errors.New("Could not find field from specified path: " + path + "")
			}
			newState := []string{value}
			flm.Data[targetNode.FullPath] = newState

			// create recursive context
			if targetNode.ResolvableField != nil {
				afterStateUpdatedFn := targetNode.ResolvableField.GetAfterStateUpdated()
				if afterStateUpdatedFn != nil {
					flm.ValidationOptions.Fields = append(flm.ValidationOptions.Fields, targetNode.FullPath)
					targetCtx := flm.CreateFieldLevelContext(targetNode)
					updatedState, err := afterStateUpdatedFn(newState, targetCtx)
					if err != nil {
						return err
					}
					flm.Data[targetNode.FullPath] = updatedState
				}
			}

			return nil
		},
		SetArr: func(path string, value []string) error {
			targetNode, err := node.GetNode(path)
			if err != nil {
				return errors.New("Could not find field from specified path: " + path + "")
			}
			flm.Data[targetNode.FullPath] = value

			// create recursive context
			if targetNode.ResolvableField != nil {
				afterStateUpdatedFn := targetNode.ResolvableField.GetAfterStateUpdated()
				if afterStateUpdatedFn != nil {
					targetCtx := flm.CreateFieldLevelContext(targetNode)
					updatedState, err := afterStateUpdatedFn(value, targetCtx)
					if err != nil {
						return err
					}
					flm.Data[targetNode.FullPath] = updatedState
				}
			}

			return nil
		},
		Get: func(path string) (string, error) {
			targetNode, err := node.GetNode(path)
			if err != nil {
				return "", errors.New("Could not find field from specified path: " + path + "")
			}

			if val, exists := flm.Data[targetNode.FullPath]; exists {
				if len(val) > 0 {
					return val[0], nil
				}
				return "", errors.New("Could not find value for field: " + targetNode.FullPath)
			}

			val := targetNode.ResolvableField.IGetDefaultValue()
			if len(val) > 0 {
				return val[0], nil
			}
			return "", errors.New("Could not find value or default value for field: " + targetNode.FullPath)
		},
		GetArr: func(path string) ([]string, error) {
			targetNode, err := node.GetNode(path)
			if err != nil {
				return []string{}, errors.New("Could not find field from specified path: " + path + "")
			}

			if val, exists := flm.Data[targetNode.FullPath]; exists {
				return val, nil
			}

			return targetNode.ResolvableField.IGetDefaultValue(), nil
		},
		Data:         flm.Data,
		WillValidate: requiresValidation,
	}
}

// ResolveForm resolves a form. It will return all resolved fields and a status result struct
func (flm *FormLifecycleManager[T]) ResolveForm() (*field.FormResolutionResult, error) {
	var resolvedFields []field.IField
	var fieldsMap = make(map[string]field.IFormField)
	allPassedValidation := true
	for _, childNode := range flm.Form.Root.SubFields.Values() {
		fctx := flm.CreateFieldLevelContext(childNode)
		resolved, failedValidation := childNode.Resolve(fctx)
		resolvedFields = append(resolvedFields, resolved)
		allPassedValidation = allPassedValidation && !failedValidation

		// Make the field map contain the entire path
		fieldsMap[childNode.FullPath] = resolved
		if layout, ok := resolved.(field.IFormLayout); ok {
			fieldsMap = util.MergeMaps(fieldsMap, layout.GetFieldMap())
		}

	}
	result := &field.FormResolutionResult{
		Fields:              resolvedFields,
		FieldsMap:           fieldsMap,
		AllValidationPassed: allPassedValidation,
	}
	return result, nil
}
