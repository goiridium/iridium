package collections

// IOrderedMap defines the minimal behavior Iridium expects from an ordered map.
// K must be comparable (Go constraint for map keys), V is any type.
//
// Implementations must preserve insertion order for Keys(), Values(), and Items().
type IOrderedMap[K comparable, V any] interface {
	// Set adds or updates the key with the given value.
	Set(key K, value V)

	// Get returns the value for the key and a boolean indicating if it exists.
	Get(key K) (V, bool)

	// Delete removes the key and its value (no-op if the key does not exist).
	Delete(key K)

	// Keys returns keys in insertion order.
	Keys() []K

	// Values returns values in the insertion order of their keys.
	Values() []V

	// Items returns key/value pairs in insertion order.
	Items() []Pair[K, V]

	// Len returns the number of entries.
	Len() int

	// DeepCopy returns a logically independent copy.
	// Implementations may choose deep or shallow semantics depending on V,
	// but should ensure future mutations do not affect the original.
	DeepCopy() IOrderedMap[K, V]

	Json() string
}
