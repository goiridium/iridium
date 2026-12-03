package field

import (
	"reflect"
	"sync"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// The form lifecycle handles every model type the same way. It keeps a form
// field as an AnyFormField, which leaves the model type out, so Go compiles
// and links the lifecycle once rather than once per model. A field context
// passed as any is the field's typed *ctxform.Field[M], and a form context
// the typed *ctxform.FormSubmit[M].

// AnyFormField is a form field with its model type left out.
type AnyFormField struct {
	field any
	node  *FieldNode
	ops   *fieldOps
}

// fieldOps are the operations on a model's fields that need its type. One
// set serves every field of the model, whatever its field type, and all but
// layoutFields are compiled once for every model (see newFieldOps).
type fieldOps struct {
	resolve      func(a *AnyFormField, ctx any) IField
	canRunLive   func(a *AnyFormField, ctx any) bool
	stateHook    func(a *AnyFormField, hook stateHook) func(state []string, ctx any) ([]string, error)
	stateCodec   func(a *AnyFormField) *AnyStateCodec
	checkValue   func(a *AnyFormField, state []string, ctx any) (bool, error)
	codecParams  func(a *AnyFormField, newCtx func() any) (map[string]string, bool)
	normalize    func(a *AnyFormField, state []string, ctx any) ([]string, bool, error)
	layoutFields func(a *AnyFormField, formCtx any) ([]*AnyFormField, bool)
	codec        *codecOps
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
	ops := newFieldOps[*ctxform.Field[T]]()
	// A layout's fields are typed by the model, so this one is compiled per
	// model.
	ops.layoutFields = func(a *AnyFormField, formCtx any) ([]*AnyFormField, bool) {
		layout, ok := a.field.(IFormFieldLayoutResolvable[T])
		if !ok {
			return nil, false
		}
		return eraseFormFields(ops, layout.GetFields(formCtx.(*ctxform.FormSubmit[T]))), true
	}
	stored, _ := fieldOpsByModel.LoadOrStore(key, ops)
	return stored.(*fieldOps)
}

// The interfaces a field implements, keyed by its context type C, as the
// operations below assert them; IFormFieldResolvable and the optional field
// interfaces have the same methods for C = *ctxform.Field[T].

type resolvesWith[C any] interface {
	Resolve(ctx C) IField
}

type valueStateWith[C any] interface {
	CheckValueState(state []string, ctx C) error
}

type stateParametersWith[C any] interface {
	StateCodecParameters(ctx C) map[string]string
}

type modelStateNormalizerWith[C any] interface {
	NormalizeStateForModel(state []string, ctx C) ([]string, error)
}

type stateCodecWith[C any] interface {
	SupportsStateType(target reflect.Type) bool
	ParseState(state []string, ctx C, target reflect.Type) (any, error)
	SerializeState(value any, ctx C) ([]string, error)
	StateFromBrowser(state []string, ctx C) ([]string, error)
	StateFromModel(state []string, ctx C) ([]string, error)
	StateForDisplay(state []string, ctx C) ([]string, error)
	StateForModel(state []string, ctx C) ([]string, error)
}

// newFieldOps returns the operations on fields whose context type is C, a
// pointer, so Go compiles them once for every model.
func newFieldOps[C ctxbase.CustomContext]() *fieldOps {
	ops := &fieldOps{codec: newCodecOps[C]()}
	ops.resolve = func(a *AnyFormField, ctx any) IField {
		return a.field.(resolvesWith[C]).Resolve(ctx.(C))
	}
	ops.canRunLive = func(a *AnyFormField, ctx any) bool {
		o, ok := a.node.opts.(*fieldOptions[C])
		fo, formOK := a.node.formOpts.(*formFieldOptions[C])
		return ok && formOK && canRunLiveCallback(o, fo, ctx.(C))
	}
	ops.stateHook = func(a *AnyFormField, hook stateHook) func(state []string, ctx any) ([]string, error) {
		o, ok := a.node.opts.(*fieldOptions[C])
		if !ok {
			return nil
		}
		var fn func(state []string, ctx C) ([]string, error)
		switch hook {
		case formatStateHook:
			fn = o.FormatStateUsingFn
		case mutateBeforeValidateHook:
			fn = o.MutateStateBeforeValidateFn
		case mutateBeforeFillHook:
			fn = o.MutateStateBeforeFillFn
		case afterStateUpdatedHook:
			fn = o.AfterStateUpdatedFn
		}
		if fn == nil {
			return nil
		}
		return func(state []string, ctx any) ([]string, error) {
			return fn(state, ctx.(C))
		}
	}
	ops.stateCodec = func(a *AnyFormField) *AnyStateCodec {
		if _, ok := a.field.(stateCodecWith[C]); ok {
			return &AnyStateCodec{codec: a.field, ops: ops.codec}
		}
		return nil
	}
	ops.checkValue = func(a *AnyFormField, state []string, ctx any) (bool, error) {
		value, ok := a.field.(valueStateWith[C])
		if !ok {
			return false, nil
		}
		return true, value.CheckValueState(state, ctx.(C))
	}
	ops.codecParams = func(a *AnyFormField, newCtx func() any) (map[string]string, bool) {
		params, ok := a.field.(stateParametersWith[C])
		if !ok {
			return nil, false
		}
		return params.StateCodecParameters(newCtx().(C)), true
	}
	ops.normalize = func(a *AnyFormField, state []string, ctx any) ([]string, bool, error) {
		normalizer, ok := a.field.(modelStateNormalizerWith[C])
		if !ok {
			return nil, false, nil
		}
		normalized, err := normalizer.NormalizeStateForModel(state, ctx.(C))
		return normalized, true, err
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

func (a *AnyFormField) Resolve(ctx any) IField { return a.ops.resolve(a, ctx) }

// CanRunLiveCallback checks to see if the field is able to run a live
// callback: it is live, and neither disabled nor read-only for ctx.
func (a *AnyFormField) CanRunLiveCallback(ctx any) bool { return a.ops.canRunLive(a, ctx) }

// The state hooks return nil when the field has none.

func (a *AnyFormField) FormatStateUsing() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a, formatStateHook)
}

func (a *AnyFormField) MutateStateBeforeValidation() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a, mutateBeforeValidateHook)
}

func (a *AnyFormField) MutateStateBeforeFill() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a, mutateBeforeFillHook)
}

func (a *AnyFormField) AfterStateUpdated() func(state []string, ctx any) ([]string, error) {
	return a.ops.stateHook(a, afterStateUpdatedHook)
}

// StateCodec returns nil when the field has no state codec.
func (a *AnyFormField) StateCodec() *AnyStateCodec { return a.ops.stateCodec(a) }

// CheckValueState reports false when the field has no value type to check
// (IFieldValueState).
func (a *AnyFormField) CheckValueState(state []string, ctx any) (bool, error) {
	return a.ops.checkValue(a, state, ctx)
}

// StateCodecParameters reports false when the field has none
// (IFieldStateParameters); newCtx builds the field context only for a field
// that has them.
func (a *AnyFormField) StateCodecParameters(newCtx func() any) (map[string]string, bool) {
	return a.ops.codecParams(a, newCtx)
}

// NormalizeStateForModel reports false when the field doesn't normalize its
// state (IFieldModelStateNormalizer).
func (a *AnyFormField) NormalizeStateForModel(state []string, ctx any) ([]string, bool, error) {
	return a.ops.normalize(a, state, ctx)
}

// LayoutFields reports false when the field is not a layout.
func (a *AnyFormField) LayoutFields(formCtx any) ([]*AnyFormField, bool) {
	return a.ops.layoutFields(a, formCtx)
}

// AnyStateCodec is a field's IFieldStateCodec with its model type left out.
type AnyStateCodec struct {
	codec any
	ops   *codecOps
}

// codecOps call a state codec's methods for fields whose context type is C.
type codecOps struct {
	supportsStateType func(codec any, target reflect.Type) bool
	parseState        func(codec any, state []string, ctx any, target reflect.Type) (any, error)
	serializeState    func(codec any, value any, ctx any) ([]string, error)
	stateFromBrowser  func(codec any, state []string, ctx any) ([]string, error)
	stateFromModel    func(codec any, state []string, ctx any) ([]string, error)
	stateForDisplay   func(codec any, state []string, ctx any) ([]string, error)
	stateForModel     func(codec any, state []string, ctx any) ([]string, error)
}

func newCodecOps[C ctxbase.CustomContext]() *codecOps {
	return &codecOps{
		supportsStateType: func(codec any, target reflect.Type) bool {
			return codec.(stateCodecWith[C]).SupportsStateType(target)
		},
		parseState: func(codec any, state []string, ctx any, target reflect.Type) (any, error) {
			return codec.(stateCodecWith[C]).ParseState(state, ctx.(C), target)
		},
		serializeState: func(codec any, value any, ctx any) ([]string, error) {
			return codec.(stateCodecWith[C]).SerializeState(value, ctx.(C))
		},
		stateFromBrowser: func(codec any, state []string, ctx any) ([]string, error) {
			return codec.(stateCodecWith[C]).StateFromBrowser(state, ctx.(C))
		},
		stateFromModel: func(codec any, state []string, ctx any) ([]string, error) {
			return codec.(stateCodecWith[C]).StateFromModel(state, ctx.(C))
		},
		stateForDisplay: func(codec any, state []string, ctx any) ([]string, error) {
			return codec.(stateCodecWith[C]).StateForDisplay(state, ctx.(C))
		},
		stateForModel: func(codec any, state []string, ctx any) ([]string, error) {
			return codec.(stateCodecWith[C]).StateForModel(state, ctx.(C))
		},
	}
}

func (c *AnyStateCodec) SupportsStateType(target reflect.Type) bool {
	return c.ops.supportsStateType(c.codec, target)
}

func (c *AnyStateCodec) ParseState(state []string, ctx any, target reflect.Type) (any, error) {
	return c.ops.parseState(c.codec, state, ctx, target)
}

func (c *AnyStateCodec) SerializeState(value any, ctx any) ([]string, error) {
	return c.ops.serializeState(c.codec, value, ctx)
}

func (c *AnyStateCodec) StateFromBrowser(state []string, ctx any) ([]string, error) {
	return c.ops.stateFromBrowser(c.codec, state, ctx)
}

func (c *AnyStateCodec) StateFromModel(state []string, ctx any) ([]string, error) {
	return c.ops.stateFromModel(c.codec, state, ctx)
}

func (c *AnyStateCodec) StateForDisplay(state []string, ctx any) ([]string, error) {
	return c.ops.stateForDisplay(c.codec, state, ctx)
}

func (c *AnyStateCodec) StateForModel(state []string, ctx any) ([]string, error) {
	return c.ops.stateForModel(c.codec, state, ctx)
}
