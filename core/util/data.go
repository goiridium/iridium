package util

func MergeMaps[K comparable, V any](a, b map[K]V) map[K]V {
	result := make(map[K]V)

	for k, v := range a {
		result[k] = v
	}

	for k, v := range b {
		result[k] = v
	}

	return result
}
