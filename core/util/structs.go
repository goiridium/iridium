package util

import (
	"encoding/json"
	"fmt"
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
