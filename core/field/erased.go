package field

import (
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

// The form lifecycle handles every model type the same way. It reaches a
// form field through IAnyFormField, which leaves the model type out, so Go
// compiles and links the lifecycle once rather than once per model. A field
// context passed as any is the field's typed *ctxForm.Field[M], and a form
// context the typed *ctxForm.FormSubmit[M].

// IAnyFormField is a form field with its model type left out.
type IAnyFormField interface {
	GetID() string
	GetName() string
	GetDataPath() string
	GetTreePath() string
	// FormIdentifier is FormIdentifierFor of the field.
	FormIdentifier() string
	Resolve(ctx any) IField
	CanRunLiveCallback(ctx any) bool
	// The state hooks return nil when the field has none.
	FormatStateUsing() func(state []string, ctx any) ([]string, error)
	MutateStateBeforeValidate() func(state []string, ctx any) ([]string, error)
	MutateStateBeforeFill() func(state []string, ctx any) ([]string, error)
	AfterStateUpdated() func(state []string, ctx any) ([]string, error)
	// StateCodec returns nil when the field has no state codec.
	StateCodec() IAnyStateCodec
	// CheckValueState reports false when the field has no value type to
	// check (IFieldValueState).
	CheckValueState(state []string, ctx any) (bool, error)
	// StateCodecParameters reports false when the field has none
	// (IFieldStateParameters); newCtx builds the field context only for a
	// field that has them.
	StateCodecParameters(newCtx func() any) (map[string]string, bool)
	// NormalizeStateForModel reports false when the field doesn't normalize
	// its state (IFieldModelStateNormalizer).
	NormalizeStateForModel(state []string, ctx any) ([]string, bool, error)
	// LayoutFields reports false when the field is not a layout.
	LayoutFields(formCtx any) ([]IAnyFormField, bool)
	// Typed is the field itself, an IFormFieldResolvable[M].
	Typed() any
}

// IAnyStateCodec is an IFieldStateCodec with its model type left out.
type IAnyStateCodec interface {
	SupportsStateType(target reflect.Type) bool
	ParseState(state []string, ctx any, target reflect.Type) (any, error)
	SerializeState(value any, ctx any) ([]string, error)
	StateFromBrowser(state []string, ctx any) ([]string, error)
	StateFromModel(state []string, ctx any) ([]string, error)
	StateForDisplay(state []string, ctx any) ([]string, error)
	StateForModel(state []string, ctx any) ([]string, error)
}

// EraseFormField returns f with its model type left out.
func EraseFormField[T core.Model](f IFormFieldResolvable[T]) IAnyFormField {
	if f == nil {
		return nil
	}
	erased := &anyFormField[T]{f: f}
	if codec, ok := f.(IFieldStateCodec[T]); ok {
		erased.codec = &anyStateCodec[T]{codec: codec}
	}
	erased.value, _ = f.(IFieldValueState[T])
	erased.params, _ = f.(IFieldStateParameters[T])
	erased.normalizer, _ = f.(IFieldModelStateNormalizer[T])
	erased.layout, _ = f.(IFormFieldLayoutResolvable[T])
	return erased
}

// EraseFormFields erases each of fields.
func EraseFormFields[T core.Model](fields []IFormFieldResolvable[T]) []IAnyFormField {
	erased := make([]IAnyFormField, 0, len(fields))
	for _, f := range fields {
		erased = append(erased, EraseFormField(f))
	}
	return erased
}

type anyFormField[T core.Model] struct {
	f          IFormFieldResolvable[T]
	codec      *anyStateCodec[T]
	value      IFieldValueState[T]
	params     IFieldStateParameters[T]
	normalizer IFieldModelStateNormalizer[T]
	layout     IFormFieldLayoutResolvable[T]
}

func (a *anyFormField[T]) GetID() string          { return a.f.GetID() }
func (a *anyFormField[T]) GetName() string        { return a.f.GetName() }
func (a *anyFormField[T]) GetDataPath() string    { return a.f.GetDataPath() }
func (a *anyFormField[T]) GetTreePath() string    { return a.f.GetTreePath() }
func (a *anyFormField[T]) FormIdentifier() string { return FormIdentifierFor(a.f) }
func (a *anyFormField[T]) Typed() any             { return a.f }

func (a *anyFormField[T]) Resolve(ctx any) IField {
	return a.f.Resolve(ctx.(*ctxForm.Field[T]))
}

func (a *anyFormField[T]) CanRunLiveCallback(ctx any) bool {
	return a.f.CanRunLiveCallback(ctx.(*ctxForm.Field[T]))
}

func eraseStateHook[T core.Model](fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) func(state []string, ctx any) ([]string, error) {
	if fn == nil {
		return nil
	}
	return func(state []string, ctx any) ([]string, error) {
		return fn(state, ctx.(*ctxForm.Field[T]))
	}
}

func (a *anyFormField[T]) FormatStateUsing() func(state []string, ctx any) ([]string, error) {
	return eraseStateHook(a.f.GetFormatStateUsing())
}

func (a *anyFormField[T]) MutateStateBeforeValidate() func(state []string, ctx any) ([]string, error) {
	return eraseStateHook(a.f.GetMutateStateBeforeValidate())
}

func (a *anyFormField[T]) MutateStateBeforeFill() func(state []string, ctx any) ([]string, error) {
	return eraseStateHook(a.f.GetMutateStateBeforeFill())
}

func (a *anyFormField[T]) AfterStateUpdated() func(state []string, ctx any) ([]string, error) {
	return eraseStateHook(a.f.GetAfterStateUpdated())
}

func (a *anyFormField[T]) StateCodec() IAnyStateCodec {
	if a.codec == nil {
		return nil
	}
	return a.codec
}

func (a *anyFormField[T]) CheckValueState(state []string, ctx any) (bool, error) {
	if a.value == nil {
		return false, nil
	}
	return true, a.value.CheckValueState(state, ctx.(*ctxForm.Field[T]))
}

func (a *anyFormField[T]) StateCodecParameters(newCtx func() any) (map[string]string, bool) {
	if a.params == nil {
		return nil, false
	}
	return a.params.StateCodecParameters(newCtx().(*ctxForm.Field[T])), true
}

func (a *anyFormField[T]) NormalizeStateForModel(state []string, ctx any) ([]string, bool, error) {
	if a.normalizer == nil {
		return nil, false, nil
	}
	normalized, err := a.normalizer.NormalizeStateForModel(state, ctx.(*ctxForm.Field[T]))
	return normalized, true, err
}

func (a *anyFormField[T]) LayoutFields(formCtx any) ([]IAnyFormField, bool) {
	if a.layout == nil {
		return nil, false
	}
	return EraseFormFields(a.layout.GetFields(formCtx.(*ctxForm.FormSubmit[T]))), true
}

type anyStateCodec[T core.Model] struct {
	codec IFieldStateCodec[T]
}

func (c *anyStateCodec[T]) SupportsStateType(target reflect.Type) bool {
	return c.codec.SupportsStateType(target)
}

func (c *anyStateCodec[T]) ParseState(state []string, ctx any, target reflect.Type) (any, error) {
	return c.codec.ParseState(state, ctx.(*ctxForm.Field[T]), target)
}

func (c *anyStateCodec[T]) SerializeState(value any, ctx any) ([]string, error) {
	return c.codec.SerializeState(value, ctx.(*ctxForm.Field[T]))
}

func (c *anyStateCodec[T]) StateFromBrowser(state []string, ctx any) ([]string, error) {
	return c.codec.StateFromBrowser(state, ctx.(*ctxForm.Field[T]))
}

func (c *anyStateCodec[T]) StateFromModel(state []string, ctx any) ([]string, error) {
	return c.codec.StateFromModel(state, ctx.(*ctxForm.Field[T]))
}

func (c *anyStateCodec[T]) StateForDisplay(state []string, ctx any) ([]string, error) {
	return c.codec.StateForDisplay(state, ctx.(*ctxForm.Field[T]))
}

func (c *anyStateCodec[T]) StateForModel(state []string, ctx any) ([]string, error) {
	return c.codec.StateForModel(state, ctx.(*ctxForm.Field[T]))
}
