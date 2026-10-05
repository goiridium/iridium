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
type IDAware interface {
	GetID() string
	SetID(string)
}

func GetID[T any](v *T) string {
	if v == nil {
		return ""
	}

	if m, ok := any(v).(interface{ GetID() string }); ok {
		return m.GetID()
	}
	if m, ok := any(*v).(interface{ GetID() string }); ok {
		return m.GetID()
	}

	info := getModelInfo[T]()
	if !info.valid {
		return ""
	}

	val := reflect.ValueOf(v).Elem()
	if val.Kind() != reflect.Struct {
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

	if m, ok := any(v).(interface{ SetID(string) }); ok {
		m.SetID(id)
		return nil
	}

	info := getModelInfo[T]()
	if !info.valid {
		return fmt.Errorf("no suitable ID field found on struct %T", *v)
	}

	val := reflect.ValueOf(v).Elem()
	f, err := val.FieldByIndexErr(info.idFieldIndex)
	if err != nil {
		return fmt.Errorf("cannot set the ID of %T: %w", *v, err)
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
	if setter, ok := any(dst).(interface{ SetID(string) }); ok {
		setter.SetID(GetID(src))
		return true
	}
	info := getModelInfo[T]()
	if !info.valid {
		return false
	}
	from, err := reflect.ValueOf(src).Elem().FieldByIndexErr(info.idFieldIndex)
	if err != nil {
		return false
	}
	to, err := reflect.ValueOf(dst).Elem().FieldByIndexErr(info.idFieldIndex)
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
}

// getModelInfo uses Generics to look up the type cache without creating value instances.
func getModelInfo[T any]() *modelInfo {
	t := reflect.TypeFor[T]()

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

	if field, ok := t.FieldByName("ID"); ok {
		info.idFieldIndex = field.Index
		info.idKind = field.Type.Kind()
		info.valid = true
		info.fieldName = field.Name
		return info
	}

	if field, ok := t.FieldByName("Id"); ok {
		info.idFieldIndex = field.Index
		info.idKind = field.Type.Kind()
		info.valid = true
		info.fieldName = field.Name
		return info
	}

	return info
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
	info := getModelInfo[T]()
	if !info.valid {
		return ""
	}
	return info.fieldName
}
