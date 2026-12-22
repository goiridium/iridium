package ctxform

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/types"
)

// Get returns the value of the field key names, as the field's own type,
// after validating it: a value the field refuses is an error.
//
//	total, err := ctx.Get(fTotal)
//
// A ref on the form's model names a field from the form's root, wherever its
// layouts put it. A ref on a repeater's row type names a field of the row
// this field sits in. GetAs reads a field by its path in the form.
//
// The field reads its state as it writes it, so a time field gives a time in
// its own zone. A slice holds every value of the field. A named type over a
// string, number or bool (type Status string) is read as that type, and so
// are a pointer to one and a slice of them. An empty field is the type's
// zero value; a pointer (GetAs[*int]) tells it from a zero. ref.As reads a
// field as another type than its own.
//
// A field already being resolved, such as the one whose callback is asking,
// answers with its current value.
func (ctx *Field[M]) Get[T any, V any](key ref.Ref[T, V]) (V, error) {
	return valueAs[V](ctx.read(string(key), reflect.TypeFor[T](), reflect.TypeFor[V]()))
}

// GetAs is Get for the field at a path in the form, read as a V: a field no
// model field backs, or a path built at run time. The path is relative to the
// layout this field sits in: a layout's name steps into it, and ".." out.
//
//	guests, err := ctx.GetAs[int]("../Details/Guests")
func (ctx *Field[M]) GetAs[V any](path string) (V, error) {
	return valueAs[V](ctx.read(path, nil, reflect.TypeFor[V]()))
}

// Set sets the value of the field key names, found as Get finds it:
// ctx.Set(fStartsAt, time.Now()). A value is written as the field writes its
// own: a time field writes a time as a wall clock in its own zone (as a date
// on a date-only field). A string is written as the browser sends it.
//
// Set returns an error, and changes nothing, when the field can't hold the
// value: one that isn't its value type ("abc" for an Integer() input), that
// its model field would refuse on save, or that a time field can't read. Set
// runs the target's AfterStateUpdated but not its rules: they run when the
// form is validated.
func (ctx *Field[M]) Set[T any, V any](key ref.Ref[T, V], value V) error {
	return ctx.write(string(key), reflect.TypeFor[T](), reflect.ValueOf(&value).Elem())
}

// SetAs is Set for the field at a path in the form, found as GetAs finds it:
// ctx.SetAs("Guests", 4). The compiler can't tell what the field holds, so a
// value it can't is only refused at run time.
func (ctx *Field[M]) SetAs[V any](path string, value V) error {
	return ctx.write(path, nil, reflect.ValueOf(&value).Elem())
}

// Raw returns this context with a Get and a GetAs that don't validate the
// value they read: ctx.Raw().Get(fTotal).
func (ctx *Field[M]) Raw() *Field[M] {
	raw := *ctx
	raw.raw = true
	return &raw
}

// valueAs returns what read answered as a V, which it read it as.
func valueAs[V any](value any, err error) (V, error) {
	if err != nil {
		var zero V
		return zero, err
	}
	return value.(V), nil
}

func (ctx *Field[M]) read(name string, owner reflect.Type, typ reflect.Type) (any, error) {
	path, err := ctx.pathOfKey(name, owner)
	if err != nil {
		return nil, err
	}
	value, err := ctx.getValue(path, basicType(typ), !ctx.raw)
	if err != nil {
		return nil, asHint(err, owner)
	}
	return convertValue(reflect.ValueOf(value), typ).Interface(), nil
}

func (ctx *Field[M]) write(name string, owner reflect.Type, value reflect.Value) error {
	path, err := ctx.pathOfKey(name, owner)
	if err != nil {
		return err
	}
	basic := convertValue(value, basicType(value.Type())).Interface()
	if text, ok := basic.(string); ok {
		return ctx.setArr(path, []string{text})
	}
	if ctx.SerializeTargetFn != nil {
		if state, handled, err := ctx.SerializeTargetFn(path, basic); err != nil {
			return err
		} else if handled {
			return ctx.setArr(path, state)
		}
	}
	state, err := types.FormatType(basic)
	if err != nil {
		return asHint(err, owner)
	}
	return ctx.setArr(path, state)
}

// asHint adds to an error about a type a field's state can't be read or
// written as how to use its text: owner is nil for a field named by its path.
func asHint(err error, owner reflect.Type) error {
	switch {
	case !errors.Is(err, types.ErrNotValueType):
		return err
	case owner == nil:
		return fmt.Errorf("%w; read it with GetAs[string], and write it as a string", err)
	}
	return fmt.Errorf("%w; name the field with ref.As[string] to use its text", err)
}

// The accessors by form path //

// These answer Get and Set, and a rule's context (see RuleContext).

func (ctx *Field[M]) get(path string, validate bool) (string, error) {
	if ctx.GetFn == nil {
		return "", errDetachedField
	}
	return ctx.GetFn(path, validate)
}

func (ctx *Field[M]) getArr(path string, validate bool) ([]string, error) {
	if ctx.GetArrFn == nil {
		return nil, errDetachedField
	}
	return ctx.GetArrFn(path, validate)
}

func (ctx *Field[M]) getValue(path string, typ reflect.Type, validate bool) (any, error) {
	state, err := ctx.getArr(path, validate)
	if err != nil {
		return nil, err
	}
	if ctx.ParseTargetFn != nil {
		if value, handled, err := ctx.ParseTargetFn(path, state, typ); err != nil || handled {
			return value, err
		}
	}
	return types.ParseType(state, typ)
}

func (ctx *Field[M]) setArr(path string, value []string) error {
	if ctx.SetArrFn == nil {
		return errDetachedField
	}
	return ctx.SetArrFn(path, value)
}

// pathOfKey returns the path in the form of the field a key names: a form
// path as it is, and a ref's found from its owner.
func (ctx *Field[M]) pathOfKey(path string, owner reflect.Type) (string, error) {
	if owner == nil {
		return path, nil
	}
	return ctx.pathOfRef(owner, path)
}

func (ctx *Field[M]) pathOfRef(owner reflect.Type, dataPath string) (string, error) {
	if ctx.PathOfRefFn == nil {
		return "", errDetachedField
	}
	return ctx.PathOfRefFn(owner, dataPath)
}

// Named types //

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

// basicType returns the type typ is read and written as: typ itself, or with
// the basic type in place of a named one, also behind a pointer or in a
// slice.
func basicType(typ reflect.Type) reflect.Type {
	switch typ.Kind() {
	case reflect.Slice:
		return reflect.SliceOf(basicType(typ.Elem()))
	case reflect.Pointer:
		return reflect.PointerTo(basicType(typ.Elem()))
	}
	if basic, ok := basicTypes[typ.Kind()]; ok {
		return basic
	}
	return typ
}

// convertValue converts v between a type and its basicType.
func convertValue(v reflect.Value, typ reflect.Type) reflect.Value {
	switch {
	case v.Type() == typ:
		return v
	case v.CanConvert(typ):
		return v.Convert(typ)
	case v.IsNil():
		return reflect.Zero(typ)
	}
	// A slice of a named type: Go converts only its elements.
	converted := reflect.MakeSlice(typ, v.Len(), v.Len())
	for i := range v.Len() {
		converted.Index(i).Set(convertValue(v.Index(i), typ.Elem()))
	}
	return converted
}
