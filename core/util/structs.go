package util

import (
	"fmt"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/form/formConfig"

	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Convert struct to url.Values (replaces StructToMap)
func StructToURLValues[T core.Model](s T) (url.Values, error) {
	values := make(url.Values)

	v := reflect.ValueOf(s)
	t := reflect.TypeOf(s)

	// Handle pointers
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return values, nil
		}
		v = v.Elem()
		t = t.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", v.Kind())
	}

	return structToURLValuesRecursive(v, t, "", values), nil
}

func structToURLValuesRecursive(v reflect.Value, t reflect.Type, prefix string, values url.Values) url.Values {
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// get field name from form tag or use struct field name
		fieldName := getFieldName(field)
		if fieldName == "-" {
			continue // Skip fields marked with form:"-"
		}

		// Build full path
		fullPath := fieldName
		if prefix != "" {
			fullPath = prefix + formConfig.NestedDelimiter + fieldName
		}

		// Handle different types
		addFieldToURLValues(fieldValue, fullPath, values)
	}

	return values
}

func addFieldToURLValues(fieldValue reflect.Value, path string, values url.Values) {
	switch fieldValue.Kind() {
	case reflect.String:
		if str := fieldValue.String(); str != "" {
			values.Set(path, str)
		}

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if i := fieldValue.Int(); i != 0 {
			values.Set(path, strconv.FormatInt(i, 10))
		}

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if u := fieldValue.Uint(); u != 0 {
			values.Set(path, strconv.FormatUint(u, 10))
		}

	case reflect.Float32, reflect.Float64:
		if f := fieldValue.Float(); f != 0 {
			values.Set(path, strconv.FormatFloat(f, 'f', -1, 64))
		}

	case reflect.Bool:
		if fieldValue.Bool() {
			values.Set(path, "1")
		}
		// Note: false values are typically omitted from forms

	case reflect.Slice:
		for j := 0; j < fieldValue.Len(); j++ {
			elem := fieldValue.Index(j)
			if elem.Kind() == reflect.Struct {
				// Handle slice of structs: addresses[0].street
				arrayPath := path + "[" + strconv.Itoa(j) + "]"
				structToURLValuesRecursive(elem, elem.Type(), arrayPath, values)
			} else {
				// Handle slice of primitives: tags[]
				values.Add(path+"[]", fmt.Sprintf("%v", elem.Interface()))
			}
		}

	case reflect.Array:
		for j := 0; j < fieldValue.Len(); j++ {
			elem := fieldValue.Index(j)
			if elem.Kind() == reflect.Struct {
				arrayPath := path + "[" + strconv.Itoa(j) + "]"
				structToURLValuesRecursive(elem, elem.Type(), arrayPath, values)
			} else {
				values.Add(path+"[]", fmt.Sprintf("%v", elem.Interface()))
			}
		}

	case reflect.Struct:
		if fieldValue.Type() == reflect.TypeOf(time.Time{}) {
			t := fieldValue.Interface().(time.Time)
			if !t.IsZero() {
				values.Set(path, t.Format("2006-01-02T15:04:05Z"))
			}
		} else {
			// Nested struct
			structToURLValuesRecursive(fieldValue, fieldValue.Type(), path, values)
		}

	case reflect.Ptr:
		if !fieldValue.IsNil() {
			addFieldToURLValues(fieldValue.Elem(), path, values)
		}

	case reflect.Interface:
		if !fieldValue.IsNil() {
			addFieldToURLValues(reflect.ValueOf(fieldValue.Interface()), path, values)
		}

	default:
		// Fallback for other types
		if !fieldValue.IsZero() {
			values.Set(path, fmt.Sprintf("%v", fieldValue.Interface()))
		}
	}
}

// Keep the original for backwards compatibility, but make it better
func StructToMap(s core.Model) (map[string]string, error) {
	values, err := StructToURLValues(s)
	if err != nil {
		return nil, err
	}

	// Convert url.Values to map[string]string (take first value only)
	result := make(map[string]string)
	for key, vals := range values {
		if len(vals) > 0 {
			result[key] = vals[0]
		}
	}

	return result, nil
}

// Enhanced StructToSlice that respects form field order and tags
func StructToSlice(s interface{}) ([]string, error) {
	v := reflect.ValueOf(s)
	t := reflect.TypeOf(s)

	// Handle pointers
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, fmt.Errorf("cannot convert nil pointer to slice")
		}
		v = v.Elem()
		t = t.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", v.Kind())
	}

	var result []string
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Skip fields marked with form:"-"
		if getFieldName(field) == "-" {
			continue
		}

		// Convert value to string
		stringValue := fieldValueToString(value)
		result = append(result, stringValue)
	}

	return result, nil
}

// New utility: get field names in order (useful for table headers)
func StructFieldNames(s interface{}) ([]string, error) {
	t := reflect.TypeOf(s)

	// Handle pointers
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", t.Kind())
	}

	var names []string
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		if !field.IsExported() {
			continue
		}

		fieldName := getFieldName(field)
		if fieldName == "-" {
			continue
		}

		names = append(names, fieldName)
	}

	return names, nil
}

// New utility: Convert url.Values back to flat map[string]string
func URLValuesToMap(values url.Values) map[string]string {
	result := make(map[string]string)
	for key, vals := range values {
		if len(vals) > 0 {
			result[key] = vals[0]
		}
	}
	return result
}

// New utility: Convert url.Values to nested map structure
func URLValuesToNestedMap(values url.Values) map[string]interface{} {
	result := make(map[string]interface{})

	for key, vals := range values {
		if len(vals) == 0 {
			continue
		}

		if strings.Contains(key, ".") {
			setNestedMapValue(result, key, vals[0])
		} else if strings.HasSuffix(key, "[]") {
			// Array field
			fieldName := strings.TrimSuffix(key, "[]")
			result[fieldName] = vals
		} else {
			if len(vals) == 1 {
				result[key] = vals[0]
			} else {
				result[key] = vals
			}
		}
	}

	return result
}

// Helper functions
func getFieldName(field reflect.StructField) string {
	if formTag := field.Tag.Get("form"); formTag != "" {
		parts := strings.Split(formTag, ",")
		return parts[0]
	}
	if jsonTag := field.Tag.Get("json"); jsonTag != "" {
		parts := strings.Split(jsonTag, ",")
		if parts[0] != "" {
			return parts[0]
		}
	}
	return field.Name
}

func fieldValueToString(value reflect.Value) string {
	if !value.IsValid() {
		return ""
	}

	if value.Kind() == reflect.Ptr && value.IsNil() {
		return ""
	}

	switch value.Kind() {
	case reflect.Ptr:
		return fieldValueToString(value.Elem())
	case reflect.String:
		return value.String()
	case reflect.Bool:
		if value.Bool() {
			return "true"
		}
		return "false"
	case reflect.Slice, reflect.Array:
		var items []string
		for i := 0; i < value.Len(); i++ {
			items = append(items, fieldValueToString(value.Index(i)))
		}
		return strings.Join(items, ", ")
	case reflect.Struct:
		if value.Type() == reflect.TypeOf(time.Time{}) {
			t := value.Interface().(time.Time)
			if t.IsZero() {
				return ""
			}
			return t.Format("2006-01-02 15:04:05")
		}
		// For other structs, you might want to return JSON or a custom format
		return fmt.Sprintf("%+v", value.Interface())
	default:
		return fmt.Sprintf("%v", value.Interface())
	}
}

func setNestedMapValue(data map[string]interface{}, path string, value string) {
	parts := strings.Split(path, ".")
	current := data

	// Navigate to the parent
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if _, exists := current[part]; !exists {
			current[part] = make(map[string]interface{})
		}
		if nested, ok := current[part].(map[string]interface{}); ok {
			current = nested
		}
	}

	// Set the final value
	current[parts[len(parts)-1]] = value
}

func StructToValues(v any) url.Values {
	values := url.Values{}
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := val.Field(i)
		if !fieldValue.CanInterface() {
			continue
		}

		key := field.Tag.Get("gorm")
		key = field.Name

		values.Add(key, fmt.Sprintf("%v", fieldValue.Interface()))
	}
	return values
}
