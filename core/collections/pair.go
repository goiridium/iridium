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

// Option is one choice of a select, radio, tab filter or the like: the key
// that is stored and submitted, and the label the user sees.
//
//	Options([]collections.Pair[string, string]{
//		collections.Option("open", "Open"),
//		collections.Option("refunded", "Refunded"),
//	})
func Option(key, label string) Pair[string, string] {
	return Pair[string, string]{Key: key, Value: label}
}
