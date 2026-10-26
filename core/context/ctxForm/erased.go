package ctxForm

import (
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/formstate"
)

// The form lifecycle handles every model type the same way. It works with a
// request's FormSubmit through Erased, which leaves the model type out, so
// Go compiles and links the lifecycle once rather than once per model.

// FieldHooks are the callbacks and flags the form lifecycle gives the field
// context of each field callback.
type FieldHooks struct {
	SetFn             func(target string, value string) error
	SetArrFn          func(target string, value []string) error
	GetFn             func(path string, validate bool) (string, error)
	LabelFn           func(path string) (string, bool)
	GetArrFn          func(path string, validate bool) ([]string, error)
	ParseStateFn      func(state []string, target reflect.Type) (any, bool, error)
	SerializeStateFn  func(value any) ([]string, bool, error)
	ParseTargetFn     func(path string, state []string, target reflect.Type) (any, bool, error)
	SerializeTargetFn func(path string, value any) ([]string, bool, error)
	FailFn            func(msg string)
	PendingFailuresFn func() []string

	WillValidateBool         bool
	ValidateLockedFieldsBool bool
	FormatStateBool          bool
}

// Erased is a form request's FormSubmit with its model type left out. Models
// are passed as any, holding a *M.
type Erased struct {
	// SubmitState is the FormSubmit's draft.
	*SubmitState

	// Typed is the *FormSubmit[M] itself, for typed callbacks.
	Typed any
	// Custom is the FormSubmit as a CustomContext.
	Custom context.CustomContext
	// Base is the request context the FormSubmit embeds.
	Base *context.Context
	// ModelType is M.
	ModelType reflect.Type

	Operation           *string
	TargetID            *string
	RecordParamStr      *string
	RecordInstanceIDStr *string
	HaltFn              *func(msg string) error

	HasDriver               func() bool
	Record                  func() (any, error)
	RefreshRecord           func() (any, error)
	SetRecordResolver       func(fn func() (any, error))
	SetFormModelResolver    func(fn func() (any, error))
	SetSavedStateReconciler func(fn func(model any) error)
	FormModel               func() (any, error)
	Save                    func() (any, error)
	// CloneForState erases the FormSubmit's CloneForState.
	CloneForState func(state *formstate.State) *Erased
	// NewField builds the typed *Field[M] a field callback receives, with a
	// copy of this FormSubmit (taking codecParameters when they are not nil)
	// and hooks.
	NewField func(hooks FieldHooks, codecParameters map[string]string) any
}

// Erase returns fs seen without its model type.
func Erase[M core.Model](fs *FormSubmit[M]) *Erased {
	if fs == nil {
		return nil
	}
	return &Erased{
		SubmitState:         &fs.SubmitState,
		Typed:               fs,
		Custom:              fs,
		Base:                &fs.Context,
		ModelType:           reflect.TypeFor[M](),
		Operation:           &fs.Operation,
		TargetID:            &fs.TargetID,
		RecordParamStr:      &fs.RecordParamStr,
		RecordInstanceIDStr: &fs.RecordInstanceIDStr,
		HaltFn:              &fs.HaltFn,
		HasDriver:           func() bool { return fs.Driver != nil },
		Record: func() (any, error) {
			record, err := fs.Record()
			return modelOrNil(record), err
		},
		RefreshRecord: func() (any, error) {
			record, err := fs.RefreshRecord()
			return modelOrNil(record), err
		},
		SetRecordResolver: func(fn func() (any, error)) {
			fs.SetRecordResolver(func() (*M, error) {
				model, err := fn()
				typed, _ := model.(*M)
				return typed, err
			})
		},
		SetFormModelResolver: func(fn func() (any, error)) {
			fs.SetFormModelResolver(func() (*M, error) {
				model, err := fn()
				typed, _ := model.(*M)
				return typed, err
			})
		},
		SetSavedStateReconciler: func(fn func(model any) error) {
			fs.SetSavedStateReconciler(func(model *M) error { return fn(modelOrNil(model)) })
		},
		FormModel: func() (any, error) {
			model, err := fs.FormModel()
			return modelOrNil(model), err
		},
		Save: func() (any, error) {
			model, err := fs.Save()
			return modelOrNil(model), err
		},
		CloneForState: func(state *formstate.State) *Erased {
			return Erase(fs.CloneForState(state))
		},
		NewField: func(hooks FieldHooks, codecParameters map[string]string) any {
			formSubmit := *fs
			if codecParameters != nil {
				formSubmit.SetStateCodecParameters(codecParameters)
			}
			return &Field[M]{
				FormSubmit:               formSubmit,
				SetFn:                    hooks.SetFn,
				SetArrFn:                 hooks.SetArrFn,
				GetFn:                    hooks.GetFn,
				LabelFn:                  hooks.LabelFn,
				GetArrFn:                 hooks.GetArrFn,
				ParseStateFn:             hooks.ParseStateFn,
				SerializeStateFn:         hooks.SerializeStateFn,
				ParseTargetFn:            hooks.ParseTargetFn,
				SerializeTargetFn:        hooks.SerializeTargetFn,
				WillValidateBool:         hooks.WillValidateBool,
				ValidateLockedFieldsBool: hooks.ValidateLockedFieldsBool,
				FormatStateBool:          hooks.FormatStateBool,
				FailFn:                   hooks.FailFn,
				PendingFailuresFn:        hooks.PendingFailuresFn,
			}
		},
	}
}

// modelOrNil returns model as any, or a nil any for a nil model, so callers
// can compare the result with nil.
func modelOrNil[M any](model *M) any {
	if model == nil {
		return nil
	}
	return model
}
