package form_test

import (
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/form"
)

func TestAutoBindArrays(t *testing.T) {
	allowed := func(keys ...string) collections.Set[string] {
		s := collections.SetOf[string]()
		for _, k := range keys {
			s.Add(k)
		}
		return s
	}
	data := func(pairs ...string) map[string][]string {
		m := map[string][]string{}
		for i := 0; i+1 < len(pairs); i += 2 {
			m[pairs[i]] = []string{pairs[i+1]}
		}
		return m
	}

	t.Run("basic: two indexed keys collapse to one multi-value key", func(t *testing.T) {
		result := form.AutoBindArrays(
			allowed("larry[0]", "larry[1]"),
			data("larry[0]", "a", "larry[1]", "b"),
		)
		if _, ok := result["larry[0]"]; ok {
			t.Error("larry[0] should have been removed")
		}
		if _, ok := result["larry[1]"]; ok {
			t.Error("larry[1] should have been removed")
		}
		vals := result["larry"]
		if len(vals) != 2 {
			t.Fatalf("expected 2 values for larry, got %d: %v", len(vals), vals)
		}
		if vals[0] != "a" || vals[1] != "b" {
			t.Errorf("expected [a b], got %v", vals)
		}
	})

	t.Run("ordering: values follow declared index not iteration order", func(t *testing.T) {
		// allowedFields is a set — iteration is random. Indices must control output order.
		result := form.AutoBindArrays(
			allowed("tag[0]", "tag[1]", "tag[2]"),
			data("tag[0]", "first", "tag[1]", "second", "tag[2]", "third"),
		)
		vals := result["tag"]
		if len(vals) != 3 {
			t.Fatalf("expected 3 values for tag, got %d: %v", len(vals), vals)
		}
		if vals[0] != "first" || vals[1] != "second" || vals[2] != "third" {
			t.Errorf("expected [first second third] in order, got %v", vals)
		}
	})

	t.Run("non-contiguous indices: each value keeps its position", func(t *testing.T) {
		// Only [0] and [2] have controls (say [1] is hidden). Positions don't
		// shift, so x[2] stays the third entry and the gap is empty.
		result := form.AutoBindArrays(
			allowed("x[0]", "x[2]"),
			data("x[0]", "val0", "x[2]", "val2"),
		)
		vals := result["x"]
		if len(vals) != 3 {
			t.Fatalf("expected 3 values, got %d: %v", len(vals), vals)
		}
		if vals[0] != "val0" || vals[1] != "" || vals[2] != "val2" {
			t.Errorf("expected [val0  val2], got %q", vals)
		}
	})

	t.Run("a position without a control keeps the existing value", func(t *testing.T) {
		// The existing values (the record's) fill the positions no control
		// submitted.
		submitted := data("x[0]", "A", "x[2]", "C")
		submitted["x"] = []string{"a", "b", "c", "d"}
		vals := form.AutoBindArrays(allowed("x[0]", "x[2]"), submitted)["x"]
		if len(vals) != 4 || vals[0] != "A" || vals[1] != "b" || vals[2] != "C" || vals[3] != "d" {
			t.Errorf("expected [A b C d], got %q", vals)
		}
	})

	t.Run("missing submission: a declared position without a value is empty", func(t *testing.T) {
		// larry[1] is registered but has no value (a switch left off is not
		// in the draft). It keeps its position, so the slice has one element
		// per declared control.
		result := form.AutoBindArrays(
			allowed("larry[0]", "larry[1]"),
			data("larry[0]", "only"),
		)
		vals := result["larry"]
		if len(vals) != 2 || vals[0] != "only" || vals[1] != "" {
			t.Fatalf("expected [only \"\"], got %q", vals)
		}
		if _, ok := result["larry[1]"]; ok {
			t.Error("larry[1] key should have been cleaned up")
		}
	})

	t.Run("declared positions past the existing values are empty", func(t *testing.T) {
		// The record holds one value and the form shows three controls,
		// none of them changed.
		existing := map[string][]string{"x": {"a"}}
		vals := form.AutoBindArrays(allowed("x[0]", "x[1]", "x[2]"), existing)["x"]
		if len(vals) != 3 || vals[0] != "a" || vals[1] != "" || vals[2] != "" {
			t.Errorf("expected [a \"\" \"\"], got %q", vals)
		}
	})

	t.Run("repeater keys are untouched", func(t *testing.T) {
		// Items[0].Name has content after ']' — must not be collapsed.
		result := form.AutoBindArrays(
			allowed("Items[0].Name", "Items[1].Name"),
			data("Items[0].Name", "Alice", "Items[1].Name", "Bob"),
		)
		if result["Items[0].Name"][0] != "Alice" {
			t.Error("Items[0].Name should be unchanged")
		}
		if result["Items[1].Name"][0] != "Bob" {
			t.Error("Items[1].Name should be unchanged")
		}
		if _, ok := result["Items"]; ok {
			t.Error("Items key must not be created from repeater keys")
		}
	})

	t.Run("non-numeric index is skipped", func(t *testing.T) {
		result := form.AutoBindArrays(
			allowed("larry[abc]"),
			data("larry[abc]", "val"),
		)
		// Non-numeric index should be left alone (skipped entirely).
		if _, ok := result["larry"]; ok {
			t.Error("larry must not be created from a non-numeric index key")
		}
	})

	t.Run("plain keys (no brackets) are unaffected", func(t *testing.T) {
		result := form.AutoBindArrays(
			allowed("name", "age"),
			data("name", "Alice", "age", "30"),
		)
		if result["name"][0] != "Alice" {
			t.Error("name should be unchanged")
		}
		if result["age"][0] != "30" {
			t.Error("age should be unchanged")
		}
	})

	t.Run("multiple independent arrays in the same form", func(t *testing.T) {
		result := form.AutoBindArrays(
			allowed("colors[0]", "colors[1]", "sizes[0]", "sizes[1]"),
			data("colors[0]", "red", "colors[1]", "blue", "sizes[0]", "S", "sizes[1]", "M"),
		)
		colors := result["colors"]
		if len(colors) != 2 || colors[0] != "red" || colors[1] != "blue" {
			t.Errorf("unexpected colors: %v", colors)
		}
		sizes := result["sizes"]
		if len(sizes) != 2 || sizes[0] != "S" || sizes[1] != "M" {
			t.Errorf("unexpected sizes: %v", sizes)
		}
	})

	t.Run("empty data map returns without panic", func(t *testing.T) {
		// The declared control still owns its position.
		result := form.AutoBindArrays(allowed("larry[0]"), map[string][]string{})
		if len(result) != 1 || len(result["larry"]) != 1 || result["larry"][0] != "" {
			t.Errorf("expected larry = [\"\"], got %v", result)
		}
	})
}
