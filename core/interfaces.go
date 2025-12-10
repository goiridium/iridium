package core

import (
	"fmt"
	"reflect"
	"sync"
)

// Model can be any struct.
type Model any

// IDAware is OPTIONAL.
// If a model implements this, the driver uses it instead of reflection (20-30x faster).
type IDAware interface {
	GetId() uint
	SetId(uint)
}

// ---------------------------------------------------------
// Generic Helper Functions
// ---------------------------------------------------------

// GetID safely retrieves the ID from a model of type T.
// We accept *T to avoid copying the struct.
// Usage: core.GetID[MyModel](&myModel)
func GetID[T any](v *T) uint {
	if v == nil {
		return 0
	}

	// 1. Interface Check (Fastest)
	// We check if the pointer *T implements the interface
	if m, ok := any(v).(interface{ GetId() uint }); ok {
		return m.GetId()
	}

	// Fallback: Check if the value T implements it (rare, but possible)
	if m, ok := any(*v).(interface{ GetId() uint }); ok {
		return m.GetId()
	}

	// 2. Reflection Fallback (Cached via Generics)
	info := getModelInfo[T]()
	if !info.valid {
		return 0
	}

	// We still need Reflection to read the specific memory address
	val := reflect.ValueOf(v).Elem() // Dereference *T to get T

	// Safety check: ensure we are looking at a struct
	if val.Kind() != reflect.Struct {
		return 0
	}

	// Direct Field Read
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
// v must be a pointer to T.
func SetID[T any](v *T, id uint) error {
	if v == nil {
		return fmt.Errorf("model is nil")
	}

	// 1. Interface Check
	if m, ok := any(v).(interface{ SetId(uint) }); ok {
		m.SetId(id)
		return nil
	}

	// 2. Reflection Fallback
	info := getModelInfo[T]()
	if !info.valid {
		// Use generic type name for error message
		tName := reflect.TypeOf((*T)(nil)).Elem().Name()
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

// ---------------------------------------------------------
// Internal Reflection Cache
// ---------------------------------------------------------

var modelCache sync.Map // map[reflect.Type]*modelInfo

type modelInfo struct {
	idFieldIndex []int
	idKind       reflect.Kind
	valid        bool
	fieldName    string
}

// getModelInfo uses Generics to look up the type cache without creating value instances.
func getModelInfo[T any]() *modelInfo {
	// Get the reflect.Type of T without allocating T
	// This is the standard Go idiom for "Type of Generic T"
	t := reflect.TypeOf((*T)(nil)).Elem()

	if v, ok := modelCache.Load(t); ok {
		return v.(*modelInfo)
	}

	// Slow path: analyze and store
	info := analyzeModel(t)
	modelCache.Store(t, info)
	return info
}

func analyzeModel(t reflect.Type) *modelInfo {
	// Unwrap pointer if T was passed as *Struct (though usually T is Struct)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	info := &modelInfo{valid: false}

	// Attempt 1: "ID"
	if field, ok := t.FieldByName("ID"); ok {
		info.idFieldIndex = field.Index
		info.idKind = field.Type.Kind()
		info.valid = true
		info.fieldName = field.Name
		return info
	}

	// Attempt 2: "Id"
	if field, ok := t.FieldByName("Id"); ok {
		info.idFieldIndex = field.Index
		info.idKind = field.Type.Kind()
		info.valid = true
		return info
	}

	// Attempt 3: "id" (lowercase - rare but possible if exported/handled specially, usually standard is Uppercase)
	if field, ok := t.FieldByName("id"); ok {
		info.idFieldIndex = field.Index
		info.idKind = field.Type.Kind()
		info.valid = true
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
