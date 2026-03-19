package collections

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func PairsFromMapUnordered[K comparable, V any](m map[K]V) []Pair[K, V] {
	out := make([]Pair[K, V], len(m))
	i := 0
	for key, value := range m {
		out[i] = Pair[K, V]{
			Key:   key,
			Value: value,
		}
		i++
	}
	return out
}
