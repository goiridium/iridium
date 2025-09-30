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

// NewOrderedMapFromPairs creates an OrderedMap pre-populated in the given order.
func NewOrderedMapFromPairs[K comparable, V any](pairs []Pair[K, V]) *OrderedMap[K, V] {
	om := NewOrderedMap[K, V]()
	om.SetPairs(pairs)
	return om
}

func NewOrderedMapFromVPairs[K comparable, V any](pairs ...Pair[K, V]) *OrderedMap[K, V] {
	return NewOrderedMapFromPairs[K, V](pairs)
}

// NewRandomOrderedMap creates an OrderedMap based on a provided map with randomized order.
func NewRandomOrderedMap[K comparable, V any](m map[K]V) *OrderedMap[K, V] {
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
	return om.keys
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
		// If marshaling fails, return ori ginal (shallow copy)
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

func (om *OrderedMap[K, V]) Json() string {
	// build a plain Go map for JSON encode
	// note: JSON objects don't keep order by spec, but modern engines preserve insertion order.
	obj := make(map[K]V, len(om.keys))
	for _, k := range om.keys {
		obj[k] = om.values[k]
	}
	b, err := json.Marshal(obj)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// JsonArray returns a JSON array of {value,label} objects for string->string maps.
func JsonStrArray(om IOrderedMap[string, string]) string {
	type item struct {
		Value string `json:"value"`
		Label string `json:"label"`
	}
	out := make([]item, 0, om.Len())
	for _, k := range om.Keys() {
		if k == "" {
			continue
		}
		label, found := om.Get(k)
		if !found {
			continue
		}
		out = append(out, item{Value: k, Label: label})
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "[]"
	}
	return string(b)
}
