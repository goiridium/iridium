package collections

import (
	"encoding/json"
)

type OrderedMap[K comparable, V any] struct {
	keys   []K
	values map[K]V
}

// NewOrderedMap creates an empty OrderedMap.
func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{
		keys:   make([]K, 0),
		values: make(map[K]V),
	}
}

// NewOrderedMapWithCapacity creates an empty OrderedMap with backing storage
// pre-sized for n entries, to avoid re-allocations when the final size is known.
func NewOrderedMapWithCapacity[K comparable, V any](capacity int) *OrderedMap[K, V] {
	return &OrderedMap[K, V]{
		keys:   make([]K, 0, capacity),
		values: make(map[K]V, capacity),
	}
}

// NewOrderedMapFromPairs creates an OrderedMap pre-populated in the given order.
func NewOrderedMapFromPairs[K comparable, V any](pairs []Pair[K, V]) *OrderedMap[K, V] {
	om := NewOrderedMap[K, V]()
	om.SetPairs(pairs)
	return om
}

func NewOrderedMapFromVPairs[K comparable, V any](pairs ...Pair[K, V]) *OrderedMap[K, V] {
	return NewOrderedMapFromPairs[K, V](pairs)
}

// OrEmpty returns m, or a new empty map when m is nil (a nil interface or a
// nil *OrderedMap in it), so a caller can use options it was given as nil.
func OrEmpty[K comparable, V any](m IOrderedMap[K, V]) IOrderedMap[K, V] {
	if m == nil {
		return NewOrderedMap[K, V]()
	}
	if p, ok := m.(*OrderedMap[K, V]); ok && p == nil {
		return NewOrderedMap[K, V]()
	}
	return m
}

// NewUnorderedMap creates an OrderedMap based on a provided map with randomized order.
func NewUnorderedMap[K comparable, V any](m map[K]V) *OrderedMap[K, V] {
	orderedMap := NewOrderedMap[K, V]()
	for k, v := range m {
		orderedMap.Set(k, v)
	}
	return orderedMap
}

// Set adds or updates the key with the given value.
func (om *OrderedMap[K, V]) Set(key K, value V) {
	if _, exists := om.values[key]; !exists {
		om.keys = append(om.keys, key)
	}
	om.values[key] = value
}

// SetPairs appends/updates entries in the given order.
func (om *OrderedMap[K, V]) SetPairs(pairs []Pair[K, V]) {
	for _, p := range pairs {
		om.Set(p.Key, p.Value)
	}
}

func (om *OrderedMap[K, V]) Items() []Pair[K, V] {
	items := make([]Pair[K, V], 0, len(om.keys))
	for _, k := range om.keys {
		items = append(items, Pair[K, V]{Key: k, Value: om.values[k]})
	}
	return items
}

// Get returns the value for the key and whether it exists.
func (om *OrderedMap[K, V]) Get(key K) (V, bool) {
	val, ok := om.values[key]
	return val, ok
}

// Keys returns the keys in insertion order.
func (om *OrderedMap[K, V]) Keys() []K {
	keys := make([]K, len(om.keys))
	copy(keys, om.keys)
	return keys
}

// Values returns the values in insertion order.
func (om *OrderedMap[K, V]) Values() []V {
	values := make([]V, 0, len(om.keys))
	for _, k := range om.keys {
		values = append(values, om.values[k])
	}
	return values
}

// Delete removes a key and its value.
func (om *OrderedMap[K, V]) Delete(key K) {
	if _, exists := om.values[key]; !exists {
		return
	}
	delete(om.values, key)

	// Remove key from keys slice
	for i, k := range om.keys {
		if k == key {
			om.keys = append(om.keys[:i], om.keys[i+1:]...)
			break
		}
	}
}

// Len returns the number of items in the map.
func (om *OrderedMap[K, V]) Len() int {
	return len(om.keys)
}

// DeepCopy creates a deep copy of the OrderedMap.
// For primitive types, this performs a shallow copy which is sufficient.
// For complex types (structs, slices, maps), this uses JSON marshaling
// to ensure a true deep copy. If JSON marshaling fails, it falls back
// to a shallow copy.
func (om *OrderedMap[K, V]) DeepCopy() IOrderedMap[K, V] {
	newOM := NewOrderedMap[K, V]()

	// Copy keys slice
	newOM.keys = make([]K, len(om.keys))
	copy(newOM.keys, om.keys)

	// Deep copy values
	for k, v := range om.values {
		newOM.values[k] = deepCopyValue(v)
	}

	return newOM
}

// deepCopyValue attempts to create a deep copy of a value using JSON marshaling.
// If marshaling fails (e.g., for types with unexported fields or channels),
// it returns the original value (shallow copy).
func deepCopyValue[V any](v V) V {
	// Try JSON marshaling for deep copy
	data, err := json.Marshal(v)
	if err != nil {
		// If marshaling fails, return original (shallow copy)
		return v
	}

	var copied V
	err = json.Unmarshal(data, &copied)
	if err != nil {
		// If unmarshaling fails, return original (shallow copy)
		return v
	}

	return copied
}
