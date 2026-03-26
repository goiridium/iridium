package tools

import (
	"maps"
)

func MapStrKeysArr[Map interface{ ~map[string]V }, V any](m Map) []string {
	var out = make([]string, len(m))
	for x := range maps.Keys(m) {
		out = append(out, x)
	}
	return out
}
