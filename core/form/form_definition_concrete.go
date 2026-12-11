package form

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core"
	traits2 "github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/notification"
)

// FormDefinitionSettings is the part of a resolved form definition that
// doesn't depend on its model.
type FormDefinitionSettings struct {
	*traits2.Actionable
	OperationStr                string
	GridColumnsMap              map[string]int
	DisabledBool                bool
	CardBool                    bool
	HideFooterBool              bool
	ReloadAfterSubmitBool       bool
	ReloadModalParentBool       bool
	RerenderAfterSubmitBool     bool
	WarnOnRecordChangeBool      bool
	SuccessNotificationObj      *notification.Notification
	SuccessNotificationDisabled bool
	RequiresConfirmationBool    bool
	ConfirmationTitleStr        string
	ConfirmationMessageStr      string
	SubmitLabelStr              string
	SubmitTooltipStr            string
	SubmitButtonComponent       templ.Component
	WarnOnUnsavedChangesBool    bool
	StateSchemaVersion          uint16
	DormantStatePaths           []string
}

type FormDefinitionConcrete[T any] struct {
	FormDefinitionSettings
	FieldsArr    []field.IFormFieldResolvable[T]
	FieldsMap    map[string]field.IFormFieldResolvable[T]
	FormHooksArr *FormLifecycleHooks[T]
	ModelDriver  driver.IDriver[T]
}

// anyFormDefinition is a resolved form definition with its model type left out,
// for the form lifecycle.
type anyFormDefinition struct {
	*FormDefinitionSettings
	FieldsArr    []*field.AnyFormField
	FieldsMap    map[string]*field.AnyFormField
	FormHooksArr *formHooks
}

// formHooks are a form's lifecycle hooks with the model type left out. Each
// takes the request's typed *ctxform.FormSubmit[M]; a nil hook is unset.
type formHooks struct {
	FillModel                   func(ctx any) (any, error)
	FillState                   func(ctx any) error
	MutateStateBeforeValidation func(ctx any) error
	MutateStateBeforeFill       func(ctx any) error
	AfterFill                   func(ctx any) error
	Validate                    func(ctx any) error
	BeforeAction                func(ctx any) error
	Action                      func(ctx any) error
	AfterAction                 func(ctx any) error
}

// eraseHook returns a form hook that takes its context as any. It is keyed
// by the context's pointer type, so Go compiles it once for every model.
func eraseHook[FS any](hook func(ctx FS) error) func(ctx any) error {
	if hook == nil {
		return nil
	}
	return func(ctx any) error { return hook(ctx.(FS)) }
}

// eraseFillModel returns a FillModel hook that takes its context as any and
// returns its model as any, nil when there is none.
func eraseFillModel[FS any, P comparable](fill func(ctx FS) (P, error)) func(ctx any) (any, error) {
	if fill == nil {
		return nil
	}
	return func(ctx any) (any, error) {
		model, err := fill(ctx.(FS))
		var none P
		if model == none {
			return nil, err
		}
		return model, err
	}
}

func eraseHooks[T core.Model](hooks *FormLifecycleHooks[T]) *formHooks {
	if hooks == nil {
		return &formHooks{}
	}
	erased := &formHooks{
		FillState:                   eraseHook(hooks.FillState),
		MutateStateBeforeValidation: eraseHook(hooks.MutateStateBeforeValidation),
		MutateStateBeforeFill:       eraseHook(hooks.MutateStateBeforeFill),
		AfterFill:                   eraseHook(hooks.AfterFill),
		Validate:                    eraseHook(hooks.Validate),
		BeforeAction:                eraseHook(hooks.BeforeAction),
		Action:                      eraseHook(hooks.Action),
		AfterAction:                 eraseHook(hooks.AfterAction),
	}
	erased.FillModel = eraseFillModel(hooks.FillModel)
	return erased
}

// eraseDefinition returns d with its model type left out.
func eraseDefinition[T core.Model](d *FormDefinitionConcrete[T]) *anyFormDefinition {
	if d == nil {
		return nil
	}
	fieldsMap := make(map[string]*field.AnyFormField, len(d.FieldsMap))
	for key, f := range d.FieldsMap {
		fieldsMap[key] = field.EraseFormField(f)
	}
	return &anyFormDefinition{
		FormDefinitionSettings: &d.FormDefinitionSettings,
		FieldsArr:              field.EraseFormFields(d.FieldsArr),
		FieldsMap:              fieldsMap,
		FormHooksArr:           eraseHooks(d.FormHooksArr),
	}
}

// AcceptedFieldsNames returns a list of field name that were defined apart of the form.
// This is to ensure crafty users don't submit forms with additional fields that don't map
// to the underlying struct in an effort to overwrite fields by guessing the underlying struct's fields.
func (fd *FormDefinitionConcrete[T]) AcceptedFieldsNames() collections.Set[string] {
	set := collections.SetOf[string]()
	for key, _ := range fd.FieldsMap {
		set.Add(key)
	}
	return set
}

func (fd *FormDefinitionConcrete[T]) GetFields() []field.IFormFieldResolvable[T] {
	return fd.FieldsArr
}
