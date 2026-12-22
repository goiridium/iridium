package ctxform

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/types"
)

// Get returns the value of the field key names, as the type key holds, after
// validating it: a value the field refuses is an error.
//
//	total, err := ctx.Get(FTotal)                    // a ref: the model field's own type
//	guests, err := ctx.Get(ref.Path[int]("Guests"))  // a form path, read as an int
//
// A ref on the form's model names a field from the form's root, wherever its
// layouts put it. A ref on a repeater's row type names a field of the row
// this field sits in. A ref.Path is relative to the layout this field sits
// in ("../Details/LastName").
//
// The field reads its state as it writes it, so a time field gives a time in
// its own zone. A slice holds every value of the field. A named type over a
// string, number or bool (type Status string) is read as that type, and so
// are a pointer to one and a slice of them. An empty field is the type's
// zero value; a pointer (ref.Path[*int]) tells it from a zero. ref.As reads
// a field as another type than its own.
//
// A field already being resolved, such as the one whose callback is asking,
// answers with its current value.
func (ctx *Field[M]) Get[V any](key ref.Field[V]) (V, error) {
	value, err := ctx.read(key.String(), key.Owner(), reflect.TypeFor[V]())
	if err != nil {
		var zero V
		return zero, err
	}
	return value.(V), nil
}

// Set sets the value of the field key names, found as Get finds it:
// ctx.Set(FStartsAt, time.Now()), ctx.Set(ref.Path[string]("Note"), "x"). A
// value is written as the field writes its own: a time field writes a time
// as a wall clock in its own zone (as a date on a date-only field). A string
// is written as the browser sends it.
//
// Set returns an error, and changes nothing, when the field can't hold the
// value: one that isn't its value type ("abc" for an Integer() input), that
// its model field would refuse on save, or that a time field can't read. Set
// runs the target's AfterStateUpdated but not its rules: they run when the
// form is validated.
func (ctx *Field[M]) Set[V any](key ref.Field[V], value V) error {
	return ctx.write(key.String(), key.Owner(), reflect.ValueOf(&value).Elem())
}

// Raw returns this context with a Get that doesn't validate the value it
// reads: ctx.Raw().Get(FTotal).
func (ctx *Field[M]) Raw() *Field[M] {
	raw := *ctx
	raw.raw = true
	return &raw
}

func (ctx *Field[M]) read(name string, owner reflect.Type, typ reflect.Type) (any, error) {
	path, err := ctx.pathOfKey(name, owner)
	if err != nil {
		return nil, err
	}
	value, err := ctx.getValue(path, basicType(typ), !ctx.raw)
	if err != nil {
		return nil, asHint(err)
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
		return asHint(err)
	}
	return ctx.setArr(path, state)
}

// asHint adds to an error about a type a field's state can't be read or
// written as how to name the field with one it can.
func asHint(err error) error {
	if errors.Is(err, types.ErrNotValueType) {
		return fmt.Errorf("%w; name the field with ref.As[string] to use its text", err)
	}
	return err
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

// ownerOf returns the type a ref.Ref's path starts from, or nil for a path
// given as a string or a ref.Path.
func ownerOf[K ref.Key](key K) reflect.Type {
	if r, ok := any(key).(interface{ Owner() reflect.Type }); ok {
		return r.Owner()
	}
	return nil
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
