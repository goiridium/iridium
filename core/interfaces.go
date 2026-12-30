package core

import (
	"encoding"
	"fmt"
	"reflect"
	"strconv"
	"sync"
)

// Model can be any struct.
type Model any

// IDAware is optional.
// If a model implements this, the driver uses it instead of reflection (20-30x faster).
// It's a nice speed improvement for high-throughput applications if required. Otherwise you can ignore this.
// It only makes reading a key faster: the model of a table still needs an exported ID field.
type IDAware interface {
	GetID() string
	SetID(string)
}

func GetID[T any](v *T) string {
	if v == nil {
		return ""
	}
	return GetIDOf(v)
}

// GetIDOf returns the ID of model, a pointer to a model, as GetID does. It
// serves code that handles every model type the same way.
func GetIDOf(model any) string {
	if model == nil {
		return ""
	}
	ptr := reflect.ValueOf(model)
	if ptr.Kind() != reflect.Pointer || ptr.IsNil() {
		return ""
	}
	if m, ok := model.(interface{ GetID() string }); ok {
		return m.GetID()
	}
	val := ptr.Elem()
	if val.Kind() != reflect.Struct {
		// A pointer to a pointer or to an interface: what it points at may
		// have GetID where the outer pointer does not. A struct needs no
		// such look, since its pointer has every method the struct has, and
		// boxing a struct here would copy it to the heap for every row.
		if m, ok := val.Interface().(interface{ GetID() string }); ok {
			return m.GetID()
		}
		return ""
	}

	info := modelInfoOf(val.Type())
	if !info.valid {
		return ""
	}

	// FieldByIndex panics when the ID is promoted through a nil embedded
	// pointer (type M struct{ *Base }); such a model has no ID yet.
	f, err := val.FieldByIndexErr(info.idFieldIndex)
	if err != nil {
		return ""
	}
	return fieldToString(f, info.idKind)
}

func SetID[T any](v *T, id string) error {
	if v == nil {
		return fmt.Errorf("model is nil")
	}
	return SetIDOf(v, id)
}

// SetIDOf sets the ID of model, a pointer to a model, as SetID does.
func SetIDOf(model any, id string) error {
	if model == nil {
		return fmt.Errorf("model is nil")
	}
	ptr := reflect.ValueOf(model)
	if ptr.Kind() != reflect.Pointer || ptr.IsNil() {
		return fmt.Errorf("model is nil")
	}
	if m, ok := model.(interface{ SetID(string) }); ok {
		m.SetID(id)
		return nil
	}

	info := modelInfoOf(ptr.Type().Elem())
	if !info.valid {
		return fmt.Errorf("no suitable ID field found on struct %s", ptr.Type().Elem())
	}

	val := ptr.Elem()
	f, err := val.FieldByIndexErr(info.idFieldIndex)
	if err != nil {
		return fmt.Errorf("cannot set the ID of %s: %w", ptr.Type().Elem(), err)
	}
	if !f.CanSet() {
		return fmt.Errorf("ID field is not settable")
	}

	return stringToField(f, info.idKind, id)
}

// CopyID gives dst the ID of src, whatever the ID's type: the value is
// copied as it is, so a key SetID cannot parse from text (an array ID)
// works too. It reports whether T has an ID it could copy.
func CopyID[T any](dst, src *T) bool {
	if dst == nil || src == nil {
		return false
	}
	return CopyIDOf(dst, src)
}

// CopyIDOf gives dst the ID of src, both pointers to the same model type, as
// CopyID does.
func CopyIDOf(dst, src any) bool {
	if dst == nil || src == nil {
		return false
	}
	dstPtr, srcPtr := reflect.ValueOf(dst), reflect.ValueOf(src)
	if dstPtr.Kind() != reflect.Pointer || srcPtr.Kind() != reflect.Pointer || dstPtr.IsNil() || srcPtr.IsNil() {
		return false
	}
	if setter, ok := dst.(interface{ SetID(string) }); ok {
		setter.SetID(GetIDOf(src))
		return true
	}
	info := modelInfoOf(dstPtr.Type().Elem())
	if !info.valid {
		return false
	}
	from, err := srcPtr.Elem().FieldByIndexErr(info.idFieldIndex)
	if err != nil {
		return false
	}
	to, err := dstPtr.Elem().FieldByIndexErr(info.idFieldIndex)
	if err != nil || !to.CanSet() {
		return false
	}
	to.Set(from)
	return true
}

func fieldToString(f reflect.Value, kind reflect.Kind) string {
	switch kind {
	case reflect.String:
		return f.String()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(f.Uint(), 10)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(f.Int(), 10)
	default:
		return fmt.Sprintf("%v", f.Interface())
	}
}

func stringToField(f reflect.Value, kind reflect.Kind, id string) error {
	// A key type that parses its own text form (uuid.UUID and similar).
	if f.CanAddr() {
		if unmarshaler, ok := f.Addr().Interface().(encoding.TextUnmarshaler); ok {
			if err := unmarshaler.UnmarshalText([]byte(id)); err != nil {
				return fmt.Errorf("cannot parse %q as %s ID: %w", id, f.Type(), err)
			}
			return nil
		}
	}
	switch kind {
	case reflect.String:
		f.SetString(id)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(id, 10, 64)
		if err != nil {
			return fmt.Errorf("cannot parse %q as uint ID: %w", id, err)
		}
		f.SetUint(n)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return fmt.Errorf("cannot parse %q as int ID: %w", id, err)
		}
		f.SetInt(n)
	default:
		return fmt.Errorf("unsupported ID field type: %v", kind)
	}
	return nil
}

//
// Reflection cache
//

var modelCache sync.Map

type modelInfo struct {
	idFieldIndex []int
	idKind       reflect.Kind
	valid        bool
	fieldName    string
	zeroID       string
}

// getModelInfo uses Generics to look up the type cache without creating value instances.
func getModelInfo[T any]() *modelInfo {
	return modelInfoOf(reflect.TypeFor[T]())
}

// modelInfoOf returns the cached analysis of model type t.
func modelInfoOf(t reflect.Type) *modelInfo {
	if v, ok := modelCache.Load(t); ok {
		return v.(*modelInfo)
	}

	info := analyzeModel(t)
	modelCache.Store(t, info)
	return info
}

func analyzeModel(t reflect.Type) *modelInfo {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	info := &modelInfo{valid: false}
	if t.Kind() != reflect.Struct {
		return info
	}

	for _, name := range []string{"ID", "Id"} {
		if field, ok := t.FieldByName(name); ok {
			info.idFieldIndex = field.Index
			info.idKind = field.Type.Kind()
			info.valid = true
			info.fieldName = field.Name
			info.zeroID = fieldToString(reflect.Zero(field.Type), info.idKind)
			break
		}
	}
	return info
}

// ZeroID returns the ID of a T that hasn't been given one: the zero value of
// its ID field, as GetID reads it ("0", or a uuid of zeros). It is empty for a
// model without an ID field.
func ZeroID[T any]() string {
	return getModelInfo[T]().zeroID
}

// ZeroIDOf returns what ZeroID does for the model type t.
func ZeroIDOf(t reflect.Type) string {
	return modelInfoOf(t).zeroID
}

// HasNumericID reports whether T's ID field is an integer kind. Integer IDs use
// zero for "not yet assigned", as GORM does.
func HasNumericID[T any]() bool {
	info := getModelInfo[T]()
	if !info.valid {
		return false
	}
	switch info.idKind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	default:
		return false
	}
}

func GetIDFieldName[T any]() string {
	return IDFieldNameOf(reflect.TypeFor[T]())
}

// IDFieldNameOf returns the name of model type t's ID field, as
// GetIDFieldName does.
func IDFieldNameOf(t reflect.Type) string {
	info := modelInfoOf(t)
	if !info.valid {
		return ""
	}
	return info.fieldName
}
