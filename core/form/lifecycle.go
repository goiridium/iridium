package form

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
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
	ActionCallback    func(ctx *context.FormSubmitContext[T], data url.Values) error
}

func NewFormLifecycleManager[T any](
	definition FormDefinition[T],
	data url.Values,
	formSubmitContext *context.FormSubmitContext[T],
	validationOptions *options.FieldValidation,
) *FormLifecycleManager[T] {
	// copy the fields from the definition

	// TODO - ENSURE YOU DON'T NEED TO COPY THE FIELDS LIKE ABOVE. The form definition is already copied so should be fine.
	// collect field hooks
	f := NewFormTree[T](definition.FieldsArr)

	// associate the plain data

	return &FormLifecycleManager[T]{
		Form:              f,
		FlatForm:          f.FlattenNodes(),
		FormHooks:         definition.FormHooksArr,
		Data:              data,
		FormCtx:           formSubmitContext,
		ActionCallback:    definition.ActionCallbackFn,
		ValidationOptions: validationOptions,
	}
}

// RunFillLifecycle executes the complete fill lifecycle
func (flm *FormLifecycleManager[T]) RunFillLifecycle() (field.FormResolutionResult, error) {
	// 1. Mutate form data before fill
	if flm.FormHooks.MutateFormDataBeforeFill != nil {
		if err := flm.FormHooks.MutateFormDataBeforeFill(flm.Data, flm.FormCtx); err != nil {
			return field.FormResolutionResult{}, err
		}
	}

	// 2. Run afterStateHydrated for each field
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
					return field.FormResolutionResult{}, err
				}
				flm.Data[path] = newState
			}
		}
	}

	results, err := flm.ResolveForm()

	// 4. After fill hook
	if flm.FormHooks.AfterFill != nil {
		if err := flm.FormHooks.AfterFill(flm.FormCtx); err != nil {
			return field.FormResolutionResult{}, err
		}
	}

	return results, err
}

// RunValidationLifecycle executes the complete validation lifecycle
func (flm *FormLifecycleManager[T]) RunValidationLifecycle() (field.FormResolutionResult, error) {
	// 1. Mutate form data before validation
	if flm.FormHooks.MutateFormDataBeforeValidation != nil {
		if err := flm.FormHooks.MutateFormDataBeforeValidation(flm.Data, flm.FormCtx); err != nil {
			return field.FormResolutionResult{}, err
		}
	}

	// 2. Prepare for validation
	if flm.FormHooks.PrepareForValidation != nil {
		if err := flm.FormHooks.PrepareForValidation(flm.FormCtx); err != nil {
			return field.FormResolutionResult{}, err
		}
	}

	// 3. Per-field validation preparation hooks (optional)
	for path, node := range flm.FlatForm {
		if node == nil {
			continue
		}
		currentState := flm.Data[path]
		fieldCtx := flm.CreateFieldLevelContext(node)
		if fieldCtx == nil {
			panic("Nil field context")
		}

		// Mutate state for validation (if implemented)
		if fv, ok := node.ResolvableField.(fieldWithMutateStateForValidation[T]); ok {
			if fn := fv.GetMutateStateForValidation(); fn != nil {
				newState, err := fn(currentState, fieldCtx)
				if err != nil {
					return field.FormResolutionResult{}, err
				}
				flm.Data[path] = newState
				currentState = newState
			}
		}

		// Before state dehydrated (if implemented)
		if bd, ok := node.ResolvableField.(fieldWithBeforeStateDehydrated[T]); ok {
			if fn := bd.GetBeforeStateDehydrated(); fn != nil {
				newState, err := fn(currentState, fieldCtx)
				if err != nil {
					return field.FormResolutionResult{}, err
				}
				flm.Data[path] = newState
				currentState = newState
			}
		}
	}

	// 4. Resolve to compute concretes + aggregate validation result
	results, err := flm.ResolveForm()
	isValid := results.AllValidationPassed

	// 5. After state dehydrated (optional, representational only)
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
					return field.FormResolutionResult{}, err
				}
				flm.Data[path] = newState
			}
		}
	}

	// 6. After validation hook
	if flm.FormHooks.AfterValidation != nil {
		if err := flm.FormHooks.AfterValidation(isValid, flm.FormCtx); err != nil {
			return field.FormResolutionResult{}, err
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

func (flm *FormLifecycleManager[T]) RunActionLifecycle() (field.FormResolutionResult, error) {
	results, err := flm.RunValidationLifecycle()
	if err != nil {
		logger.Assert("Failed validation lifecycle!")
		return results, err
	}
	// Fail out if any of the form's validation didn't pass...
	if !results.AllValidationPassed {
		return results, err
	}
	err = flm.RunBeforeActionLifecycle()
	if err != nil {
		logger.Assert("Before Action Lifecycle failed!")
		return results, err
	}
	if flm.ActionCallback == nil {
		logger.Assert("No action callback defined for your form. You need to define this!")
		return results, nil
	}
	err = flm.ActionCallback(flm.FormCtx, flm.Data)
	if err != nil {
		logger.Assert("Failed action callback for form!")
		return results, err
	}
	err = flm.RunAfterActionLifecycle()
	if err != nil {
		logger.Assert("Failed After Action Lifecycle")
		return results, err
	}
	return results, err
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
func (flm *FormLifecycleManager[T]) HandleStateUpdate(fieldPath string) (field.FormResolutionResult, error) {
	currentState := flm.Data[fieldPath]
	if node, exists := flm.FlatForm[fieldPath]; exists && node != nil {
		// Perform a check whether this node's field is actually ALLOWED to run a live callback (if field is disabled, not allowed for example).
		if !node.ResolvableField.CanRunLiveCallback(flm.CreateFieldLevelContext(node)) {
			return field.FormResolutionResult{}, errors.New("Cannot run live callback for field: " + fieldPath)
		}

		hookfn := node.ResolvableField.GetAfterStateUpdated()
		if hookfn == nil {
			flm.Data[fieldPath] = currentState
			return field.FormResolutionResult{}, nil
		}
		updatedState, err := hookfn(currentState, flm.CreateFieldLevelContext(node))
		if err != nil {
			logger.Assert("Error handling state update for field: %s", fieldPath)
			return field.FormResolutionResult{}, err
		}
		flm.Data[fieldPath] = updatedState
	} else {
		return field.FormResolutionResult{}, errors.New("Could not find field: " + fieldPath)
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

// Resolver
func (flm *FormLifecycleManager[T]) ResolveForm() (field.FormResolutionResult, error) {
	var resolvedFields []field.IField
	var fieldsMap = make(map[string]field.IFormField)
	allPassedValidation := true
	for _, childNode := range flm.Form.Root.SubFields.Values() {
		fctx := flm.CreateFieldLevelContext(childNode)
		resolved, failedValidation := childNode.Resolve(fctx)
		resolvedFields = append(resolvedFields, resolved)
		allPassedValidation = allPassedValidation && !failedValidation

		// append all fields into new map
		fieldsMap[childNode.Name] = resolved
		if layout, ok := resolved.(field.IFormLayout); ok {
			fieldsMap = util.MergeMaps(fieldsMap, layout.GetFieldMap())
		}

	}
	result := field.FormResolutionResult{
		Fields:              resolvedFields,
		FieldsMap:           fieldsMap,
		AllValidationPassed: allPassedValidation,
	}
	return result, nil
}
