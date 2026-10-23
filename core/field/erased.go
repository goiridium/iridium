package field

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

// The form lifecycle handles every model type the same way. It keeps a form
// field as an AnyFormField, which leaves the model type out, so Go compiles
// and links the lifecycle once rather than once per model. A field context
// passed as any is the field's typed *ctxForm.Field[M], and a form context
// the typed *ctxForm.FormSubmit[M].

// AnyFormField is a form field with its model type left out.
type AnyFormField struct {
	field any
	node  *FieldNode
	ops   *fieldOps
}

// fieldOps are the operations on a model's fields that need its type. One
// set serves every field of the model, whatever its field type, so a model
// links them once.
type fieldOps struct {
	resolve      func(f any, ctx any) IField
	canRunLive   func(f any, ctx any) bool
	stateHook    func(f any, hook stateHook) func(state []string, ctx any) ([]string, error)
	stateCodec   func(f any) IAnyStateCodec
	checkValue   func(f any, state []string, ctx any) (bool, error)
	codecParams  func(f any, newCtx func() any) (map[string]string, bool)
	normalize    func(f any, state []string, ctx any) ([]string, bool, error)
	layoutFields func(f any, formCtx any) ([]*AnyFormField, bool)
}

type stateHook int

const (
	formatStateHook stateHook = iota
	mutateBeforeValidateHook
	mutateBeforeFillHook
	afterStateUpdatedHook
)

// fieldOpsByModel holds each model type's fieldOps.
var fieldOpsByModel sync.Map

func fieldOpsFor[T core.Model]() *fieldOps {
	key := reflect.TypeFor[T]()
	if ops, ok := fieldOpsByModel.Load(key); ok {
		return ops.(*fieldOps)
	}
	ops, _ := fieldOpsByModel.LoadOrStore(key, newFieldOps[T]())
	return ops.(*fieldOps)
}

func newFieldOps[T core.Model]() *fieldOps {
	ops := &fieldOps{}
	ops.resolve = func(f any, ctx any) IField {
		return f.(IFormFieldResolvable[T]).Resolve(ctx.(*ctxForm.Field[T]))
	}
	ops.canRunLive = func(f any, ctx any) bool {
		base := FormBase(f.(IFormFieldResolvable[T]))
		return base != nil && base.canRunLiveCallback(ctx.(*ctxForm.Field[T]))
	}
	ops.stateHook = func(f any, hook stateHook) func(state []string, ctx any) ([]string, error) {
		base := FormBase(f.(IFormFieldResolvable[T]))
		if base == nil {
			return nil
		}
		var fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
		switch hook {
		case formatStateHook:
			fn = base.FormatStateUsingFn
		case mutateBeforeValidateHook:
			fn = base.MutateStateBeforeValidateFn
		case mutateBeforeFillHook:
			fn = base.MutateStateBeforeFillFn
		case afterStateUpdatedHook:
			fn = base.AfterStateUpdatedFn
		}
		if fn == nil {
			return nil
		}
		return func(state []string, ctx any) ([]string, error) {
			return fn(state, ctx.(*ctxForm.Field[T]))
		}
	}
	ops.stateCodec = func(f any) IAnyStateCodec {
		if codec, ok := f.(IFieldStateCodec[T]); ok {
			return &anyStateCodec[T]{codec: codec}
		}
		return nil
	}
	ops.checkValue = func(f any, state []string, ctx any) (bool, error) {
		value, ok := f.(IFieldValueState[T])
		if !ok {
			return false, nil
		}
		return true, value.CheckValueState(state, ctx.(*ctxForm.Field[T]))
	}
	ops.codecParams = func(f any, newCtx func() any) (map[string]string, bool) {
		params, ok := f.(IFieldStateParameters[T])
		if !ok {
			return nil, false
		}
		return params.StateCodecParameters(newCtx().(*ctxForm.Field[T])), true
	}
	ops.normalize = func(f any, state []string, ctx any) ([]string, bool, error) {
		normalizer, ok := f.(IFieldModelStateNormalizer[T])
		if !ok {
			return nil, false, nil
		}
		normalized, err := normalizer.NormalizeStateForModel(state, ctx.(*ctxForm.Field[T]))
		return normalized, true, err
	}
	ops.layoutFields = func(f any, formCtx any) ([]*AnyFormField, bool) {
		layout, ok := f.(IFormFieldLayoutResolvable[T])
		if !ok {
			return nil, false
		}
		return eraseFormFields(ops, layout.GetFields(formCtx.(*ctxForm.FormSubmit[T]))), true
	}
	return ops
}

// EraseFormField returns f with its model type left out.
func EraseFormField[T core.Model](f IFormFieldResolvable[T]) *AnyFormField {
	if f == nil {
		return nil
	}
	return &AnyFormField{field: f, node: f.FieldNode(), ops: fieldOpsFor[T]()}
}

// EraseFormFields erases each of fields.
func EraseFormFields[T core.Model](fields []IFormFieldResolvable[T]) []*AnyFormField {
	return eraseFormFields(fieldOpsFor[T](), fields)
}

func eraseFormFields[T core.Model](ops *fieldOps, fields []IFormFieldResolvable[T]) []*AnyFormField {
	erased := make([]*AnyFormField, 0, len(fields))
	for _, f := range fields {
		erased = append(erased, &AnyFormField{field: f, node: f.FieldNode(), ops: ops})
	}
	return erased
}

// Node returns the field's name and its place in its form.
func (a *AnyFormField) Node() *FieldNode { return a.node }

// Typed is the field itself, an IFormFieldResolvable[M].
func (a *AnyFormField) Typed() any { return a.field }

func (a *AnyFormField) Resolve(ctx any) IField { return a.ops.resolve(a.field, ctx) }

// CanRunLiveCallback checks to see if the field is able to run a live
// callback: it is live, and neither disabled nor read-only for ctx.
func (a *AnyFormField) CanRunLiveCallback(ctx any) bool { return a.ops.canRunLive(a.field, ctx) }

// The state hooks return nil when the field has none.

func (a *AnyFormField) FormatStateUsing() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a.field, formatStateHook)
}

func (a *AnyFormField) MutateStateBeforeValidate() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a.field, mutateBeforeValidateHook)
}

func (a *AnyFormField) MutateStateBeforeFill() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a.field, mutateBeforeFillHook)
}

func (a *AnyFormField) AfterStateUpdated() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a.field, afterStateUpdatedHook)
}

// StateCodec returns nil when the field has no state codec.
func (a *AnyFormField) StateCodec() IAnyStateCodec { return a.ops.stateCodec(a.field) }

// CheckValueState reports false when the field has no value type to check
// (IFieldValueState).
func (a *AnyFormField) CheckValueState(state []string, ctx any) (bool, error) {
	return a.ops.checkValue(a.field, state, ctx)
}

// StateCodecParameters reports false when the field has none
// (IFieldStateParameters); newCtx builds the field context only for a field
// that has them.
func (a *AnyFormField) StateCodecParameters(newCtx func() any) (map[string]string, bool) {
	return a.ops.codecParams(a.field, newCtx)
}

// NormalizeStateForModel reports false when the field doesn't normalize its
// state (IFieldModelStateNormalizer).
func (a *AnyFormField) NormalizeStateForModel(state []string, ctx any) ([]string, bool, error) {
	return a.ops.normalize(a.field, state, ctx)
}

// LayoutFields reports false when the field is not a layout.
func (a *AnyFormField) LayoutFields(formCtx any) ([]*AnyFormField, bool) {
	return a.ops.layoutFields(a.field, formCtx)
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
