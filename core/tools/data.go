package tools

import "maps"

func MergeMaps[K comparable, V any](a, b map[K]V) map[K]V {
	result := make(map[K]V)

	maps.Copy(result, a)

	maps.Copy(result, b)

	return result
}
