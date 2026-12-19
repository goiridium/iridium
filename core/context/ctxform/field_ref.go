package ctxform

import (
	"reflect"
	"time"

	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/types"
)

// GetRef is GetAs for the field r names, read as the field's own Go type,
// which the ref carries:
//
//	total, err := ctx.GetRef(ref.Of(func(o *Order) *float64 { return &o.Total }))
//
// A ref on the form's model names a field from the form's root, wherever
// its layouts put it. A ref on a repeater's row type names a field of the
// row this field sits in. A named type over a string, number or bool (an
// enum such as `type Status string`) is read as that type.
func (ctx *Field[M]) GetRef[R any, V any](r ref.Ref[R, V]) (V, error) {
	var zero V
	path, err := ctx.pathOfRef(reflect.TypeFor[R](), string(r))
	if err != nil {
		return zero, err
	}
	typ := reflect.TypeFor[V]()
	read := basicType(typ)
	value, err := ctx.GetValue(path, read)
	if err != nil {
		return zero, err
	}
	if read == typ {
		return value.(V), nil
	}
	return reflect.ValueOf(value).Convert(typ).Interface().(V), nil
}

// SetRef is Set for the field r names, found as GetRef finds it; value is
// the field's own Go type, so the compiler refuses a value the field can't
// hold.
func (ctx *Field[M]) SetRef[R any, V any](r ref.Ref[R, V], value V) error {
	path, err := ctx.pathOfRef(reflect.TypeFor[R](), string(r))
	if err != nil {
		return err
	}
	rv := reflect.ValueOf(value)
	if read := basicType(rv.Type()); read != rv.Type() {
		rv = rv.Convert(read)
	}
	if text, ok := rv.Interface().(string); ok {
		if ctx.SetFn == nil {
			return errDetachedField
		}
		return ctx.SetFn(path, text)
	}
	return ctx.setTyped(path, rv.Interface(), types.ToStringArrAny(rv.Interface()))
}

func (ctx *Field[M]) pathOfRef(owner reflect.Type, dataPath string) (string, error) {
	if ctx.PathOfRefFn == nil {
		return "", errDetachedField
	}
	return ctx.PathOfRefFn(owner, dataPath)
}

// basicTypes are the types a named type over a string, number or bool is
// read and written as.
var basicTypes = map[reflect.Kind]reflect.Type{
	reflect.String: reflect.TypeFor[string](), reflect.Bool: reflect.TypeFor[bool](),
	reflect.Int: reflect.TypeFor[int](), reflect.Int8: reflect.TypeFor[int8](),
	reflect.Int16: reflect.TypeFor[int16](), reflect.Int32: reflect.TypeFor[int32](),
	reflect.Int64: reflect.TypeFor[int64](), reflect.Uint: reflect.TypeFor[uint](),
	reflect.Uint8: reflect.TypeFor[uint8](), reflect.Uint16: reflect.TypeFor[uint16](),
	reflect.Uint32: reflect.TypeFor[uint32](), reflect.Uint64: reflect.TypeFor[uint64](),
	reflect.Float32: reflect.TypeFor[float32](), reflect.Float64: reflect.TypeFor[float64](),
}

// basicType returns the type typ is read as: typ itself, or for a named
// type over a basic one, that basic type.
func basicType(typ reflect.Type) reflect.Type {
	if typ == reflect.TypeFor[time.Time]() {
		return typ
	}
	if basic, ok := basicTypes[typ.Kind()]; ok {
		return basic
	}
	return typ
}
