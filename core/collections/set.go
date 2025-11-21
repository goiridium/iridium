package collections

// Set is a basic implementation of a set type
type Set[T comparable] map[T]struct{}

// Create a new set from elements
func SetOf[T comparable](xs ...T) Set[T] {
	m := Set[T]{}
	for _, x := range xs {
		m[x] = struct{}{}
	}
	return m
}

// Add one or more elements to the set
func (s Set[T]) Add(xs ...T) {
	for _, x := range xs {
		s[x] = struct{}{}
	}
}

// Remove elements from the set
func (s Set[T]) Remove(xs ...T) {
	for _, x := range xs {
		delete(s, x)
	}
}

// Check if the set contains an element
func (s Set[T]) Contains(x T) bool {
	_, ok := s[x]
	return ok
}

// Return the number of elements in the set
func (s Set[T]) Size() int {
	return len(s)
}

// Clear all elements from the set
func (s Set[T]) Clear() {
	for k := range s {
		delete(s, k)
	}
}

// Convert set to a slice
func (s Set[T]) ToSlice() []T {
	out := make([]T, 0, len(s))
	for k := range s {
		out = append(out, k)
	}
	return out
}

// Union returns a new set with elements from both sets
func (s Set[T]) Union(other Set[T]) Set[T] {
	result := Set[T]{}
	for k := range s {
		result[k] = struct{}{}
	}
	for k := range other {
		result[k] = struct{}{}
	}
	return result
}

// Intersection returns a new set with elements common to both sets
func (s Set[T]) Intersection(other Set[T]) Set[T] {
	result := Set[T]{}
	for k := range s {
		if other.Contains(k) {
			result[k] = struct{}{}
		}
	}
	return result
}

// Difference returns a new set with elements in s but not in other
func (s Set[T]) Difference(other Set[T]) Set[T] {
	result := Set[T]{}
	for k := range s {
		if !other.Contains(k) {
			result[k] = struct{}{}
		}
	}
	return result
}
