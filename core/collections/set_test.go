package collections_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
)

// Helper function to safely compare two slices of comparable type T,
// ignoring element order, which is necessary for map-backed structures.
func compareSlicesOrderAgnostic[T comparable](t *testing.T, actual []T, expected []T, msg string) {
	t.Helper()

	if len(actual) != len(expected) {
		t.Fatalf("%s: Slice length mismatch. Expected %d, got %d. Actual: %v, Expected: %v", msg, len(expected), len(actual), actual, expected)
	}

	// Convert expected slice to a set for O(1) lookups
	expectedSet := make(map[T]struct{})
	for _, x := range expected {
		expectedSet[x] = struct{}{}
	}

	// Check if every element in the actual slice is in the expected set
	for _, x := range actual {
		if _, ok := expectedSet[x]; !ok {
			t.Fatalf("%s: Actual slice contains unexpected element %v. Actual: %v, Expected: %v", msg, x, actual, expected)
		}
	}

	// Also verify no duplicates are present in the actual slice
	actualSet := make(map[T]struct{})
	for _, x := range actual {
		if _, ok := actualSet[x]; ok {
			t.Fatalf("%s: Actual slice contains a duplicate element: %v. Actual: %v", msg, x, actual)
		}
		actualSet[x] = struct{}{}
	}
}

// Test SetOf, Size, and Contains functions
func TestSetOf(t *testing.T) {
	t.Run("int set creation and size", func(t *testing.T) {
		s := collections.SetOf(1, 2, 3, 2, 1) // Test duplicates
		expectedSize := 3
		if s.Size() != expectedSize {
			t.Errorf("SetOf(1, 2, 3, 2, 1).Size() = %d, want %d", s.Size(), expectedSize)
		}
		if !s.Contains(3) {
			t.Errorf("Set should contain 3")
		}
		if s.Contains(99) {
			t.Errorf("Set should not contain 99")
		}
	})

	t.Run("string set creation and size", func(t *testing.T) {
		s := collections.SetOf("a", "b", "c", "a")
		expectedSize := 3
		if s.Size() != expectedSize {
			t.Errorf("SetOf(\"a\", \"b\", \"c\", \"a\").Size() = %d, want %d", s.Size(), expectedSize)
		}
		if !s.Contains("b") {
			t.Errorf("Set should contain 'b'")
		}
	})
}

// Test Add, Remove, and Contains functions
func TestSetModification(t *testing.T) {
	s := collections.SetOf(10, 20)

	t.Run("Add new elements", func(t *testing.T) {
		s.Add(30, 40)
		expectedSize := 4
		if s.Size() != expectedSize {
			t.Errorf("After Add(30, 40), Size() = %d, want %d", s.Size(), expectedSize)
		}
		if !s.Contains(40) {
			t.Errorf("Set should contain 40 after Add")
		}
	})

	t.Run("Add existing elements (idempotency)", func(t *testing.T) {
		s.Add(10, 20)
		expectedSize := 4 // Size should not change
		if s.Size() != expectedSize {
			t.Errorf("After Add(10, 20), Size() = %d, want %d", s.Size(), expectedSize)
		}
	})

	t.Run("Remove existing elements", func(t *testing.T) {
		s.Delete(10, 40)
		expectedSize := 2
		if s.Size() != expectedSize {
			t.Errorf("After Delete(10, 40), Size() = %d, want %d", s.Size(), expectedSize)
		}
		if s.Contains(10) || s.Contains(40) {
			t.Errorf("Set should not contain 10 or 40 after Remove")
		}
	})

	t.Run("Remove non-existing elements (no panic)", func(t *testing.T) {
		s.Delete(100, 200)
		expectedSize := 2 // Size should not change
		if s.Size() != expectedSize {
			t.Errorf("After Delete(100, 200), Size() = %d, want %d", s.Size(), expectedSize)
		}
	})
}

// Test Clear function
func TestSetClear(t *testing.T) {
	s := collections.SetOf("a", "b", "c")
	s.Clear()

	expectedSize := 0
	if s.Size() != expectedSize {
		t.Errorf("After Clear(), Size() = %d, want %d", s.Size(), expectedSize)
	}
	if s.Contains("a") {
		t.Errorf("Set should not contain any elements after Clear()")
	}
}

// Test ToSlice function
func TestSetToSlice(t *testing.T) {
	t.Run("int set ToSlice", func(t *testing.T) {
		s := collections.SetOf(5, 1, 3)
		actual := s.ToSlice()
		expected := []int{1, 3, 5}
		// Use order-agnostic comparison
		compareSlicesOrderAgnostic(t, actual, expected, "ToSlice result")
	})

	t.Run("empty set ToSlice", func(t *testing.T) {
		s := collections.Set[float64]{}
		actual := s.ToSlice()
		expected := []float64{}
		if len(actual) != 0 {
			t.Errorf("ToSlice() on empty set returned size %d, want 0", len(actual))
		}
		// Use order-agnostic comparison (redundant for empty, but good practice)
		compareSlicesOrderAgnostic(t, actual, expected, "ToSlice result on empty set")
	})
}

// Test Union, Intersection, and Difference functions
func TestSetRelations(t *testing.T) {
	// String sets for testing
	s1 := collections.SetOf("a", "b", "c")
	s2 := collections.SetOf("c", "d", "e")

	t.Run("Union", func(t *testing.T) {
		unionSet := s1.Union(s2)
		expected := []string{"a", "b", "c", "d", "e"}
		actual := unionSet.ToSlice()
		compareSlicesOrderAgnostic(t, actual, expected, "Union result")
	})

	t.Run("Intersection", func(t *testing.T) {
		intersectionSet := s1.Intersection(s2)
		expected := []string{"c"}
		actual := intersectionSet.ToSlice()
		compareSlicesOrderAgnostic(t, actual, expected, "Intersection result")
	})

	t.Run("Difference (s1 - s2)", func(t *testing.T) {
		differenceSet := s1.Difference(s2)
		expected := []string{"a", "b"}
		actual := differenceSet.ToSlice()
		compareSlicesOrderAgnostic(t, actual, expected, "Difference (s1 - s2) result")
	})

	t.Run("Difference (s2 - s1)", func(t *testing.T) {
		differenceSet := s2.Difference(s1)
		expected := []string{"d", "e"}
		actual := differenceSet.ToSlice()
		compareSlicesOrderAgnostic(t, actual, expected, "Difference (s2 - s1) result")
	})

	// Test with disjoint sets
	s3 := collections.SetOf(1, 2)
	s4 := collections.SetOf(3, 4)

	t.Run("Disjoint Intersection", func(t *testing.T) {
		intersectionSet := s3.Intersection(s4)
		expected := []int{}
		actual := intersectionSet.ToSlice()
		compareSlicesOrderAgnostic(t, actual, expected, "Disjoint Intersection result")
	})

	t.Run("Disjoint Union", func(t *testing.T) {
		unionSet := s3.Union(s4)
		expected := []int{1, 2, 3, 4}
		actual := unionSet.ToSlice()
		compareSlicesOrderAgnostic(t, actual, expected, "Disjoint Union result")
	})

	t.Run("Difference with empty set", func(t *testing.T) {
		emptySet := collections.Set[int]{}
		differenceSet := s3.Difference(emptySet)
		expected := []int{1, 2}
		actual := differenceSet.ToSlice()
		compareSlicesOrderAgnostic(t, actual, expected, "Difference with empty set result")
	})
}
