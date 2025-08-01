package util

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func StructToMap(s interface{}) (map[string]string, error) {
	jsonBytes, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}

	// Unmarshal to map[string]interface{}
	var tempMap map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &tempMap); err != nil {
		return nil, err
	}

	// Convert all values to strings
	result := make(map[string]string)
	for k, v := range tempMap {
		result[k] = fmt.Sprintf("%v", v)
	}

	return result, nil
}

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

		// Convert value to string
		var stringValue string
		if !value.IsValid() {
			stringValue = ""
		} else if value.Kind() == reflect.Ptr && value.IsNil() {
			stringValue = ""
		} else {
			stringValue = fmt.Sprintf("%v", value.Interface())
		}

		result = append(result, stringValue)
	}

	return result, nil
}
