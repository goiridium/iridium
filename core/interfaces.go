package core

import (
	"fmt"
	"reflect"
	"sync"
)

// Model can be any struct.
type Model any

// IDAware is optional.
// If a model implements this, the driver uses it instead of reflection (20-30x faster).
// It's a nice speed improvement for high-throughput applications if required. Otherwise you can ignore this.
type IDAware interface {
	GetId() uint
	SetId(uint)
}

// GetID safely retrieves the ID from a model of type T.
// We accept *T to avoid copying the struct.
// Usage: core.GetID[MyModel](&myModel)
func GetID[T any](v *T) uint {
	if v == nil {
		return 0
	}

	// Defer to interfaces if possible
	if m, ok := any(v).(interface{ GetId() uint }); ok {
		return m.GetId()
	}
	if m, ok := any(*v).(interface{ GetId() uint }); ok {
		return m.GetId()
	}

	// Reflection Fallback (Cached via Generics)
	info := getModelInfo[T]()
	if !info.valid {
		return 0
	}

	val := reflect.ValueOf(v).Elem() // Dereference *T to get T

	// Safety check: ensure we are looking at a struct
	if val.Kind() != reflect.Struct {
		return 0
	}

	f := val.FieldByIndex(info.idFieldIndex)
	switch info.idKind {
	case reflect.Uint, reflect.Uint64, reflect.Uint32:
		return uint(f.Uint())
	case reflect.Int, reflect.Int64, reflect.Int32:
		return uint(f.Int())
	}

	return 0
}

// SetID safely sets the ID on a model of type T.
func SetID[T any](v *T, id uint) error {
	if v == nil {
		return fmt.Errorf("model is nil")
	}

	// Check if interface is implemented
	if m, ok := any(v).(interface{ SetId(uint) }); ok {
		m.SetId(id)
		return nil
	}

	// Reflection fallback
	info := getModelInfo[T]()
	if !info.valid {
		tName := reflect.TypeFor[T]().Name()
		return fmt.Errorf("no suitable 'ID' or 'Id' field found on struct %s", tName)
	}

	val := reflect.ValueOf(v).Elem()

	if val.Kind() != reflect.Struct {
		return fmt.Errorf("SetID expects a struct pointer, got pointer to %v", val.Kind())
	}

	f := val.FieldByIndex(info.idFieldIndex)
	if !f.CanSet() {
		return fmt.Errorf("field is not settable (ensure it is exported)")
	}

	switch info.idKind {
	case reflect.Uint, reflect.Uint64, reflect.Uint32:
		f.SetUint(uint64(id))
	case reflect.Int, reflect.Int64, reflect.Int32:
		f.SetInt(int64(id))
	}

	return nil
}

//
// Reflection cache
//

var modelCache sync.Map // map[reflect.Type]*modelInfo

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

	if field, ok := t.FieldByName("id"); ok {
		info.idFieldIndex = field.Index
		info.idKind = field.Type.Kind()
		info.valid = true
		info.fieldName = field.Name
		return info
	}

	return info
}

func GetIDFieldName[T any]() string {
	info := getModelInfo[T]()
	if !info.valid {
		return ""
	}
	return info.fieldName
}
