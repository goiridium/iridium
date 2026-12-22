package fieldutil

import (
	"database/sql"
	"reflect"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/form/formconfig"
)

// ModelCollectionLen returns the length of the slice or array at a form data
// path (e.g. a repeater's name) on model. Names resolve the way the form
// decoder resolves them: the `form` tag, else the Go field name, with
// anonymous structs flattened. A nil slice has length 0.
func ModelCollectionLen(model any, path string) (int, bool) {
	value, ok := modelPath(model, path)
	if !ok {
		return 0, false
	}
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return 0, true
		}
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.Slice, reflect.Array:
		return value.Len(), true
	}
	return 0, false
}

// PadModelCollection extends the slice at path on model with zero values until
// it has n elements. Arrays, shorter paths and unresolvable paths are left as
// they are.
func PadModelCollection(model any, path string, n int) {
	value, ok := modelPath(model, path)
	if !ok || value.Kind() != reflect.Slice || !value.CanSet() || value.Len() >= n {
		return
	}
	value.Set(reflect.AppendSlice(value, reflect.MakeSlice(value.Type(), n-value.Len(), n-value.Len())))
}

// KeepEmptyCollection makes the nil slice at a form data path on model the
// empty slice record holds there, so a list saved with no rows stays an empty
// list. It changes nothing when record holds nil or rows there.
func KeepEmptyCollection(model, record any, path string) {
	value, ok := modelPath(model, path)
	if !ok || value.Kind() != reflect.Slice || !value.IsNil() || !value.CanSet() {
		return
	}
	stored, ok := modelPath(record, path)
	if !ok || stored.Kind() != reflect.Slice || stored.IsNil() || stored.Len() != 0 {
		return
	}
	value.Set(reflect.MakeSlice(value.Type(), 0, 0))
}

// ModelCollection returns the slice or array at a form data path on model,
// resolved like ModelCollectionLen.
func ModelCollection(model any, path string) (reflect.Value, bool) {
	value, ok := modelPath(model, path)
	if !ok || (value.Kind() != reflect.Slice && value.Kind() != reflect.Array) {
		return reflect.Value{}, false
	}
	return value, true
}

func modelPath(model any, path string) (reflect.Value, bool) {
	if model == nil {
		return reflect.Value{}, false
	}
	value := reflect.ValueOf(model)
	if value.Kind() == reflect.Pointer && value.IsNil() {
		return reflect.Value{}, false
	}
	for _, part := range strings.Split(path, formconfig.DataPathDelimiter) {
		var ok bool
		if value, ok = formField(value, part); !ok {
			return reflect.Value{}, false
		}
	}
	return value, true
}

func formField(value reflect.Value, name string) (reflect.Value, bool) {
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return reflect.Value{}, false
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return reflect.Value{}, false
	}
	typ := value.Type()
	var embedded []int
	for i := range typ.NumField() {
		f := typ.Field(i)
		if f.Anonymous {
			embedded = append(embedded, i)
		}
		if !f.IsExported() && !f.Anonymous {
			continue
		}
		tag, _, _ := strings.Cut(f.Tag.Get("form"), ",")
		if tag == "-" {
			continue
		}
		if tag == "" {
			tag = f.Name
		}
		if tag == name {
			return value.Field(i), true
		}
	}
	for _, i := range embedded {
		if found, ok := formField(value.Field(i), name); ok {
			return found, true
		}
	}
	return reflect.Value{}, false
}

// ModelValue returns the value at a form data path ("Items[0].Due") on model,
// resolved like ModelFieldType: a row index takes that row of the slice or
// array.
func ModelValue(model any, path string) (reflect.Value, bool) {
	value := reflect.ValueOf(model)
	for _, part := range strings.Split(path, formconfig.DataPathDelimiter) {
		name, rows, indexed := strings.Cut(part, "[")
		var ok bool
		if value, ok = formField(value, name); !ok {
			return reflect.Value{}, false
		}
		if !indexed {
			continue
		}
		for _, row := range strings.Split(strings.TrimSuffix(rows, "]"), "][") {
			for value.Kind() == reflect.Pointer && !value.IsNil() {
				value = value.Elem()
			}
			index, err := strconv.Atoi(row)
			if err != nil || (value.Kind() != reflect.Slice && value.Kind() != reflect.Array) || index < 0 || index >= value.Len() {
				return reflect.Value{}, false
			}
			value = value.Index(index)
		}
	}
	return value, true
}

// ModelFieldType returns the Go type of the field at a form data path
// ("Items[0].Count") on model type t, resolved like ModelCollectionLen; a row
// index takes the slice's or array's element type.
func ModelFieldType(t reflect.Type, path string) (reflect.Type, bool) {
	for _, part := range strings.Split(path, formconfig.DataPathDelimiter) {
		name, _, _ := strings.Cut(part, "[")
		f, ok := ModelField(t, name)
		if !ok {
			return nil, false
		}
		t = f.Type
		for range strings.Count(part, "[") {
			t = derefType(t)
			if t.Kind() != reflect.Slice && t.Kind() != reflect.Array {
				return nil, false
			}
			t = t.Elem()
		}
	}
	return t, true
}

// HoldsBool reports whether the field at a form data path on model type t
// holds a bool: a bool or a null one (sql.NullBool, sql.Null[bool]), a pointer
// to either, or a list of them.
func HoldsBool(t reflect.Type, path string) bool {
	held, ok := ModelFieldType(t, path)
	if !ok {
		return false
	}
	for held.Kind() == reflect.Pointer || held.Kind() == reflect.Slice || held.Kind() == reflect.Array {
		held = held.Elem()
	}
	return held.Kind() == reflect.Bool || held == reflect.TypeFor[sql.NullBool]() || held == reflect.TypeFor[sql.Null[bool]]()
}

func derefType(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// ModelField returns the Go field of model type t that the form field name
// saves into, resolved like ModelCollectionLen, so its Go name can differ. A
// name with a path in it ("Author.Name") finds none.
func ModelField(t reflect.Type, name string) (reflect.StructField, bool) {
	t = derefType(t)
	if t == nil || t.Kind() != reflect.Struct {
		return reflect.StructField{}, false
	}
	var embedded []reflect.Type
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Anonymous {
			embedded = append(embedded, f.Type)
		}
		if !f.IsExported() && !f.Anonymous {
			continue
		}
		tag, _, _ := strings.Cut(f.Tag.Get("form"), ",")
		if tag == "-" {
			continue
		}
		if tag == "" {
			tag = f.Name
		}
		if tag == name {
			return f, true
		}
	}
	for _, e := range embedded {
		if found, ok := ModelField(e, name); ok {
			return found, true
		}
	}
	return reflect.StructField{}, false
}
