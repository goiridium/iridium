package rules

import (
	"testing"
)

func TestArrayBasics(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := ArrayBetween[TestStruct](1, 2)(ctx, []string{"a", "b"}); !ok {
		t.Fatal("array between pass")
	}
	if ok, _ := ArrayContains[TestStruct]("x")(ctx, []string{"a", "x"}); !ok {
		t.Fatal("array contains pass")
	}
	if ok, _ := ArrayDoesntContain[TestStruct]("x")(ctx, []string{"a", "b"}); !ok {
		t.Fatal("array doesnt contain pass")
	}
	if ok, _ := ArrayDistinct[TestStruct]()(ctx, []string{"a", "b"}); !ok {
		t.Fatal("array distinct pass")
	}
}

func TestArrayBetween(t *testing.T) {
	ctx := NewFieldContext()
	cb := ArrayBetween[TestStruct](2, 4)

	// Should pass - within range
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass with 3 items")
	}

	// Should fail - too few
	if ok, _ := cb(ctx, []string{"a"}); ok {
		t.Fatal("expected fail with 1 item")
	}

	// Should fail - too many
	if ok, _ := cb(ctx, []string{"a", "b", "c", "d", "e"}); ok {
		t.Fatal("expected fail with 5 items")
	}
}

func TestArrayContains(t *testing.T) {
	ctx := NewFieldContext()
	cb := ArrayContains[TestStruct]("target")

	// Should pass
	if ok, _ := cb(ctx, []string{"a", "target", "b"}); !ok {
		t.Fatal("expected pass when contains target")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); ok {
		t.Fatal("expected fail when doesn't contain target")
	}
}

func TestArrayDoesntContain(t *testing.T) {
	ctx := NewFieldContext()
	cb := ArrayDoesntContain[TestStruct]("forbidden")

	// Should pass
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass when doesn't contain forbidden")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"a", "forbidden", "c"}); ok {
		t.Fatal("expected fail when contains forbidden")
	}
}

func TestDistinct(t *testing.T) {
	ctx := NewFieldContext()
	cb := Distinct[TestStruct]()

	// Should pass - all unique
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass with unique values")
	}

	// Should fail - has duplicates
	if ok, _ := cb(ctx, []string{"a", "b", "a"}); ok {
		t.Fatal("expected fail with duplicate values")
	}

	// Should pass - empty strings are ignored
	if ok, _ := cb(ctx, []string{"a", "", "b", ""}); !ok {
		t.Fatal("expected pass with empty strings")
	}
}

func TestInArray(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{"allowed": {"a", "b", "c"}})
	cb := InArray[TestStruct]("allowed")

	// Should pass - all values in allowed list
	if ok, _ := cb(ctx, []string{"a", "b"}); !ok {
		t.Fatal("expected pass when values in allowed list")
	}

	// Should fail - contains value not in allowed list
	if ok, _ := cb(ctx, []string{"a", "x"}); ok {
		t.Fatal("expected fail when value not in allowed list")
	}

	// Should pass - empty values are skipped
	if ok, _ := cb(ctx, []string{"a", "", "b"}); !ok {
		t.Fatal("expected pass with empty values")
	}
}

func TestMinCount(t *testing.T) {
	ctx := NewFieldContext()
	cb := MinCount[TestStruct](2)

	// Should pass
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass with 3 items")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"a"}); ok {
		t.Fatal("expected fail with 1 item")
	}

	// Empty strings don't count
	if ok, _ := cb(ctx, []string{"a", "", ""}); ok {
		t.Fatal("expected fail with only 1 non-empty item")
	}
}

func TestMaxCount(t *testing.T) {
	ctx := NewFieldContext()
	cb := MaxCount[TestStruct](2)

	// Should pass
	if ok, _ := cb(ctx, []string{"a", "b"}); !ok {
		t.Fatal("expected pass with 2 items")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); ok {
		t.Fatal("expected fail with 3 items")
	}
}

func TestCountBetween(t *testing.T) {
	ctx := NewFieldContext()
	cb := CountBetween[TestStruct](2, 4)

	// Should pass - at minimum
	if ok, _ := cb(ctx, []string{"a", "b"}); !ok {
		t.Fatal("expected pass with 2 items")
	}

	// Should pass - at maximum
	if ok, _ := cb(ctx, []string{"a", "b", "c", "d"}); !ok {
		t.Fatal("expected pass with 4 items")
	}

	// Should fail - below minimum
	if ok, _ := cb(ctx, []string{"a"}); ok {
		t.Fatal("expected fail with 1 item")
	}

	// Should fail - above maximum
	if ok, _ := cb(ctx, []string{"a", "b", "c", "d", "e"}); ok {
		t.Fatal("expected fail with 5 items")
	}
}

func TestArrayLimits(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := ArrayMax[TestStruct](2)(ctx, []string{"x", "y"}); !ok {
		t.Fatal("array max pass")
	}
	if ok, _ := ArrayMin[TestStruct](1)(ctx, []string{"x"}); !ok {
		t.Fatal("array min pass")
	}
	if ok, _ := ArraySize[TestStruct](2)(ctx, []string{"x", "y"}); !ok {
		t.Fatal("array size pass")
	}
}

func TestArraySize(t *testing.T) {
	ctx := NewFieldContext()
	cb := ArraySize[TestStruct](3)

	// Should pass - exact count
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass with exactly 3 items")
	}

	// Should fail - too few
	if ok, _ := cb(ctx, []string{"a", "b"}); ok {
		t.Fatal("expected fail with 2 items")
	}

	// Should fail - too many
	if ok, _ := cb(ctx, []string{"a", "b", "c", "d"}); ok {
		t.Fatal("expected fail with 4 items")
	}
}

func TestArrayDistinct(t *testing.T) {
	ctx := NewFieldContext()
	cb := ArrayDistinct[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass with distinct values")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"a", "b", "a"}); ok {
		t.Fatal("expected fail with duplicate values")
	}
}
