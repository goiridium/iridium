package ctxform

import (
	"reflect"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/formstate"
)

// The form lifecycle handles every model type the same way. It works with a
// request's FormSubmit through Erased, which leaves the model type out, so
// Go compiles and links the lifecycle once rather than once per model.

// FieldHooks are the callbacks and flags the form lifecycle gives the field
// context of each field callback.
type FieldHooks struct {
	// Path is the field's path in the form ("Items[0].Name"), which names it
	// in the error of a callback of the field that fails.
	Path              string
	SetFn             func(target string, value string) error
	SetArrFn          func(target string, value []string) error
	GetFn             func(path string, validate bool) (string, error)
	LabelFn           func(path string) (string, bool)
	PathOfFn          func(dataPath string) (string, error)
	GetArrFn          func(path string, validate bool) ([]string, error)
	ParseStateFn      func(state []string, target reflect.Type) (any, bool, error)
	SerializeStateFn  func(value any) ([]string, bool, error)
	ParseTargetFn     func(path string, state []string, target reflect.Type) (any, bool, error)
	SerializeTargetFn func(path string, value any) ([]string, bool, error)
	FailFn            func(msg string)
	PendingFailuresFn func() []string
	TakenFn           func(value string, holders HoldersFunc) (bool, error)
	// RefusalFn words why the form can't hold what was submitted in the field
	// (Refusal). Nil when it can.
	RefusalFn func(ctx any) string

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
	Custom ctxbase.CustomContext
	// Base is the request context the FormSubmit embeds.
	Base *ctxbase.Context
	// ModelType is M.
	ModelType reflect.Type

	Operation           *string
	TargetID            *string
	RecordParamStr      *string
	RecordInstanceIDStr *string
	// CreatesRecord marks a form whose operation was set to create: its route
	// doesn't name its record.
	CreatesRecord *bool
	HaltFn        *func(msg string) error

	// HasDriver reports whether the form has a driver to save through.
	HasDriver               func() bool
	Record                  func() (any, error)
	RefreshRecord           func() (any, error)
	SetRecordResolver       func(fn func() (any, error))
	SetFormModelResolver    func(fn func() (model any, zeros []any, err error))
	SetSavedStateReconciler func(fn func(model any) error)
	FormModel               func() (any, error)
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
		CreatesRecord:       &fs.createsRecord,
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
		SetFormModelResolver: func(fn func() (any, []any, error)) {
			fs.SetFormModelResolver(func() (*M, []any, error) {
				model, zeros, err := fn()
				typed, _ := model.(*M)
				return typed, zeros, err
			})
		},
		SetSavedStateReconciler: func(fn func(model any) error) {
			fs.SetSavedStateReconciler(func(model *M) error { return fn(modelOrNil(model)) })
		},
		FormModel: func() (any, error) {
			model, err := fs.FormModel()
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
				PathOfFn:                 hooks.PathOfFn,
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
				TakenFn:                  hooks.TakenFn,
				fieldExtras:              fieldExtras{path: hooks.Path, refusal: hooks.RefusalFn},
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
