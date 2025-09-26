package collections

import (
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
)

// Test helper struct for deep copy testing
type TestStruct struct {
	Name  string
	Count int
	Tags  []string
}

func TestNewOrderedMap(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()
	if om == nil {
		t.Fatal("collections.NewOrderedMap returned nil")
	}
	if om.Len() != 0 {
		t.Errorf("Expected length 0, got %d", om.Len())
	}
}

func TestSet(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()

	// Test setting new key
	om.Set("first", 1)
	if om.Len() != 1 {
		t.Errorf("Expected length 1, got %d", om.Len())
	}

	// Test updating existing key
	om.Set("first", 10)
	if om.Len() != 1 {
		t.Errorf("Expected length 1 after update, got %d", om.Len())
	}

	value, exists := om.Get("first")
	if !exists {
		t.Error("Expected key to exist")
	}
	if value != 10 {
		t.Errorf("Expected value 10, got %d", value)
	}
}

func TestGet(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()

	// Test getting non-existent key
	_, exists := om.Get("nonexistent")
	if exists {
		t.Error("Expected key to not exist")
	}

	// Test getting existing key
	om.Set("test", 42)
	value, exists := om.Get("test")
	if !exists {
		t.Error("Expected key to exist")
	}
	if value != 42 {
		t.Errorf("Expected value 42, got %d", value)
	}
}

func TestKeys(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()

	// Test empty map
	keys := om.Keys()
	if len(keys) != 0 {
		t.Errorf("Expected empty keys slice, got %v", keys)
	}

	// Test insertion order
	om.Set("first", 1)
	om.Set("second", 2)
	om.Set("third", 3)

	keys = om.Keys()
	expected := []string{"first", "second", "third"}
	if !reflect.DeepEqual(keys, expected) {
		t.Errorf("Expected keys %v, got %v", expected, keys)
	}
}

func TestValues(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()

	// Test empty map
	values := om.Values()
	if len(values) != 0 {
		t.Errorf("Expected empty values slice, got %v", values)
	}

	// Test insertion order
	om.Set("first", 10)
	om.Set("second", 20)
	om.Set("third", 30)

	values = om.Values()
	expected := []int{10, 20, 30}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("Expected values %v, got %v", expected, values)
	}
}

func TestItems(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()

	// Test empty map
	items := om.Items()
	if len(items) != 0 {
		t.Errorf("Expected empty items slice, got %v", items)
	}

	// Test insertion order
	om.Set("first", 10)
	om.Set("second", 20)

	items = om.Items()
	expected := []collections.Pair[string, int]{
		{Key: "first", Value: 10},
		{Key: "second", Value: 20},
	}

	if !reflect.DeepEqual(items, expected) {
		t.Errorf("Expected items %v, got %v", expected, items)
	}
}

func TestDelete(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()

	// Test deleting from empty map
	om.Delete("nonexistent")
	if om.Len() != 0 {
		t.Errorf("Expected length 0, got %d", om.Len())
	}

	// Test deleting existing key
	om.Set("first", 1)
	om.Set("second", 2)
	om.Set("third", 3)

	om.Delete("second")

	if om.Len() != 2 {
		t.Errorf("Expected length 2, got %d", om.Len())
	}

	_, exists := om.Get("second")
	if exists {
		t.Error("Expected deleted key to not exist")
	}

	// Verify order is maintained
	keys := om.Keys()
	expected := []string{"first", "third"}
	if !reflect.DeepEqual(keys, expected) {
		t.Errorf("Expected keys %v, got %v", expected, keys)
	}
}

func TestLen(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()

	if om.Len() != 0 {
		t.Errorf("Expected length 0, got %d", om.Len())
	}

	om.Set("test", 1)
	if om.Len() != 1 {
		t.Errorf("Expected length 1, got %d", om.Len())
	}

	om.Set("test2", 2)
	if om.Len() != 2 {
		t.Errorf("Expected length 2, got %d", om.Len())
	}

	om.Delete("test")
	if om.Len() != 1 {
		t.Errorf("Expected length 1 after delete, got %d", om.Len())
	}
}

func TestDeepCopy_Primitives(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()
	om.Set("first", 10)
	om.Set("second", 20)
	om.Set("third", 30)

	copied := om.DeepCopy()

	// Verify copy is separate instance
	if om == copied {
		t.Error("DeepCopy should return a different instance")
	}

	// Verify contents are equal
	if !reflect.DeepEqual(om.Keys(), copied.Keys()) {
		t.Errorf("Keys should be equal. Original: %v, Copy: %v", om.Keys(), copied.Keys())
	}

	if !reflect.DeepEqual(om.Values(), copied.Values()) {
		t.Errorf("Values should be equal. Original: %v, Copy: %v", om.Values(), copied.Values())
	}

	// Verify modifications don't affect original
	copied.Set("fourth", 40)
	if om.Len() == copied.Len() {
		t.Error("Modifications to copy should not affect original")
	}

	// Verify original key modifications don't affect copy
	om.Set("fifth", 50)
	if copied.Len() != 4 {
		t.Errorf("Expected copy length 4, got %d", copied.Len())
	}
}

func TestDeepCopy_Structs(t *testing.T) {
	om := collections.NewOrderedMap[string, TestStruct]()

	original := TestStruct{
		Name:  "test",
		Count: 5,
		Tags:  []string{"tag1", "tag2"},
	}

	om.Set("test", original)

	copied := om.DeepCopy()

	// Verify deep copy worked
	copiedStruct, exists := copied.Get("test")
	if !exists {
		t.Fatal("Expected copied struct to exist")
	}

	// Verify contents are equal but separate
	if !reflect.DeepEqual(original, copiedStruct) {
		t.Errorf("Structs should be equal. Original: %+v, Copy: %+v", original, copiedStruct)
	}

	// Modify original struct's slice to verify deep copy
	original.Tags = append(original.Tags, "tag3")
	om.Set("test", original)

	// Copied struct should still have original tags
	copiedStruct, _ = copied.Get("test")
	if len(copiedStruct.Tags) != 2 {
		t.Errorf("Expected copied struct to have 2 tags, got %d", len(copiedStruct.Tags))
	}
}

func TestDeepCopy_EmptyMap(t *testing.T) {
	om := collections.NewOrderedMap[string, int]()
	copied := om.DeepCopy()

	if copied.Len() != 0 {
		t.Errorf("Expected copied empty map length 0, got %d", copied.Len())
	}

	// Verify we can still use the copied map
	copied.Set("test", 1)
	if copied.Len() != 1 {
		t.Errorf("Expected copied map length 1 after set, got %d", copied.Len())
	}

	if om.Len() != 0 {
		t.Errorf("Original map should still be empty, got length %d", om.Len())
	}
}

func TestDeepCopy_ComplexTypes(t *testing.T) {
	om := collections.NewOrderedMap[int, []string]()

	slice1 := []string{"a", "b", "c"}
	slice2 := []string{"d", "e", "f"}

	om.Set(1, slice1)
	om.Set(2, slice2)

	copied := om.DeepCopy()

	// Verify slices are deeply copied
	copiedSlice1, _ := copied.Get(1)
	copiedSlice2, _ := copied.Get(2)

	if !reflect.DeepEqual(slice1, copiedSlice1) {
		t.Errorf("Slice 1 should be equal. Original: %v, Copy: %v", slice1, copiedSlice1)
	}

	if !reflect.DeepEqual(slice2, copiedSlice2) {
		t.Errorf("Slice 2 should be equal. Original: %v, Copy: %v", slice2, copiedSlice2)
	}

	// Modify original slice
	slice1[0] = "modified"
	om.Set(1, slice1)

	// Copied slice should be unchanged
	copiedSlice1, _ = copied.Get(1)
	if copiedSlice1[0] != "a" {
		t.Errorf("Copied slice should be unchanged, got first element: %s", copiedSlice1[0])
	}
}

// Benchmark tests
func BenchmarkSet(b *testing.B) {
	om := collections.NewOrderedMap[int, string]()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		om.Set(i, "value")
	}
}

func BenchmarkGet(b *testing.B) {
	om := collections.NewOrderedMap[int, string]()

	// Setup
	for i := 0; i < 1000; i++ {
		om.Set(i, "value")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		om.Get(i % 1000)
	}
}

func BenchmarkDeepCopy(b *testing.B) {
	om := collections.NewOrderedMap[int, TestStruct]()

	// Setup
	for i := 0; i < 100; i++ {
		om.Set(
			i, TestStruct{
				Name:  "test",
				Count: i,
				Tags:  []string{"tag1", "tag2", "tag3"},
			},
		)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = om.DeepCopy()
	}
}
