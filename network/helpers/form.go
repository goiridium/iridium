package helpers

import (
	"mime/multipart"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
)

type FormData struct {
	Values url.Values
	Files  map[string][]*multipart.FileHeader
}

// Enhanced form parser that handles all cases
func GetFormData(r *http.Request) (*FormData, error) {
	// Handle multipart forms (file uploads)
	if strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(config.Config.MultiPartFormSizeBytes); err != nil {
			return nil, err
		}
		return &FormData{
			Values: r.MultipartForm.Value,
			Files:  r.MultipartForm.File,
		}, nil
	}

	// Handle regular forms
	if err := r.ParseForm(); err != nil {
		return nil, err
	}

	return &FormData{
		Values: r.PostForm,
		Files:  make(map[string][]*multipart.FileHeader),
	}, nil
}

func GetFormStruct[T core.Model](r *http.Request) (T, error) {
	form, err := GetFormData(r)
	if err != nil {
		var zero T
		return zero, err
	}
	return BindFormToStruct[T](form)
}

// Convert form data to struct using reflection + struct tags
func BindFormToStruct[T core.Model](formData *FormData) (T, error) {
	var result T

	// Create a nested map from dot notation
	nestedData := createNestedMap(formData.Values)

	// Use reflection to populate the struct
	err := populateStruct(reflect.ValueOf(&result).Elem(), nestedData)
	return result, err
}

// Convert dot notation to nested map
func createNestedMap(values url.Values) map[string]interface{} {
	result := make(map[string]interface{})

	for key, vals := range values {
		if len(vals) == 0 {
			continue
		}

		// Handle arrays like "tags[]" or "addresses[0].street"
		if strings.Contains(key, "[") {
			setArrayValue(result, key, vals)
		} else if strings.Contains(key, ".") {
			// Handle nested objects like "user.profile.bio"
			setNestedValue(result, key, vals[0])
		} else {
			// Simple field
			if len(vals) == 1 {
				result[key] = vals[0]
			} else {
				result[key] = vals // MultipleBool values
			}
		}
	}

	return result
}

func setNestedValue(data map[string]interface{}, path string, value string) {
	parts := strings.Split(path, ".")
	current := data

	// Navigate to the parent
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if _, exists := current[part]; !exists {
			current[part] = make(map[string]interface{})
		}
		current = current[part].(map[string]interface{})
	}

	// Set the final value
	current[parts[len(parts)-1]] = value
}

func setArrayValue(data map[string]interface{}, key string, values []string) {
	// Handle "tags[]" format
	if strings.HasSuffix(key, "[]") {
		fieldName := strings.TrimSuffix(key, "[]")
		data[fieldName] = values
		return
	}

	// Handle "addresses[0].street" format
	if matches := regexp.MustCompile(`^([^[]+)\[(\d+)\]\.(.+)$`).FindStringSubmatch(key); len(matches) == 4 {
		arrayName := matches[1]
		index, _ := strconv.Atoi(matches[2])
		fieldName := matches[3]

		// Ensure array exists
		if _, exists := data[arrayName]; !exists {
			data[arrayName] = make([]map[string]interface{}, 0)
		}

		array := data[arrayName].([]map[string]interface{})

		// Extend array if needed
		for len(array) <= index {
			array = append(array, make(map[string]interface{}))
		}

		// Set nested value in array element
		setNestedValue(array[index], fieldName, values[0])
		data[arrayName] = array
	}
}

// Populate struct using reflection
func populateStruct(v reflect.Value, data map[string]interface{}) error {
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		if !fieldValue.CanSet() {
			continue
		}

		// Get field name from form tag or use struct field name
		fieldName := field.Name
		if formTag := field.Tag.Get("form"); formTag != "" && formTag != "-" {
			parts := strings.Split(formTag, ",")
			if parts[0] != "" {
				fieldName = parts[0]
			}
		}

		// Get value from data
		if value, exists := data[fieldName]; exists {
			if err := setFieldValue(fieldValue, value); err != nil {
				return err
			}
		}
	}

	return nil
}

func setFieldValue(fieldValue reflect.Value, value interface{}) error {
	switch fieldValue.Kind() {
	case reflect.String:
		if str, ok := value.(string); ok {
			fieldValue.SetString(str)
		}

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if str, ok := value.(string); ok {
			if intVal, err := strconv.ParseInt(str, 10, 64); err == nil {
				fieldValue.SetInt(intVal)
			}
		}

	case reflect.Bool:
		if str, ok := value.(string); ok {
			boolVal := str == "1" || str == "true" || str == "on"
			fieldValue.SetBool(boolVal)
		}

	case reflect.Slice:
		if slice, ok := value.([]string); ok {
			return setSliceValue(fieldValue, slice)
		}
		if arrayData, ok := value.([]map[string]interface{}); ok {
			return setStructSliceValue(fieldValue, arrayData)
		}

	case reflect.Struct:
		if fieldValue.Type() == reflect.TypeOf(time.Time{}) {
			if str, ok := value.(string); ok {
				if t, err := time.Parse("2006-01-02", str); err == nil {
					fieldValue.Set(reflect.ValueOf(t))
				}
			}
		} else if nestedData, ok := value.(map[string]interface{}); ok {
			return populateStruct(fieldValue, nestedData)
		}

	case reflect.Ptr:
		if fieldValue.IsNil() {
			fieldValue.Set(reflect.New(fieldValue.Type().Elem()))
		}
		return setFieldValue(fieldValue.Elem(), value)
	}

	return nil
}

func setSliceValue(fieldValue reflect.Value, values []string) error {
	slice := reflect.MakeSlice(fieldValue.Type(), len(values), len(values))

	for i, val := range values {
		elem := slice.Index(i)
		if err := setFieldValue(elem, val); err != nil {
			return err
		}
	}

	fieldValue.Set(slice)
	return nil
}

func setStructSliceValue(fieldValue reflect.Value, arrayData []map[string]interface{}) error {
	elemType := fieldValue.Type().Elem()
	slice := reflect.MakeSlice(fieldValue.Type(), len(arrayData), len(arrayData))

	for i, itemData := range arrayData {
		elem := slice.Index(i)
		if elemType.Kind() == reflect.Ptr {
			elem.Set(reflect.New(elemType.Elem()))
			if err := populateStruct(elem.Elem(), itemData); err != nil {
				return err
			}
		} else {
			if err := populateStruct(elem, itemData); err != nil {
				return err
			}
		}
	}

	fieldValue.Set(slice)
	return nil
}
