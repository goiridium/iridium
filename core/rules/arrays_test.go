package rules

import (
	"testing"
)

func TestArrayContains(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayContains("target")

	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "target", "b"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c"}); ok {
		t.Fatal("expected fail")
	}
}

func TestArrayDoesntContain(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayDoesntContain("target")

	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "target", "b"}); ok {
		t.Fatal("expected pass")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected fail")
	}
}

func TestArrayDistinct(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayDistinct()

	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass with unique values")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "a"}); ok {
		t.Fatal("expected fail with duplicates")
	}
	// Verifies TrimSpace and empty check logic
	if ok, _ := rule.ValidationCallback(ctx, []string{"a ", " ", "b", ""}); !ok {
		t.Fatal("expected pass with empty/whitespace strings ignored")
	}
}

func TestArrayCountBetween(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayCountBetween(2, 4)

	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c"}); !ok {
		t.Fatal("expected pass with 3 items")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"a"}); ok {
		t.Fatal("expected fail with 1 item")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c", "d", "e"}); ok {
		t.Fatal("expected fail with 5 items")
	}
}

func TestArrayCounts(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("MinCount", func(t *testing.T) {
		rule := ArrayMinCount(2)
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c"}); !ok {
			t.Fatal("min count pass")
		}
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", ""}); ok {
			t.Fatal("min count should fail with 1 non-empty")
		}
	})

	t.Run("MaxCount", func(t *testing.T) {
		rule := ArrayMaxCount(2)
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b"}); !ok {
			t.Fatal("max count pass")
		}
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c"}); ok {
			t.Fatal("max count fail")
		}
	})

	t.Run("ExactCount", func(t *testing.T) {
		rule := ArrayCount(3)
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "c"}); !ok {
			t.Fatal("exact count pass")
		}
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b"}); ok {
			t.Fatal("exact count fail")
		}
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b", "", "", "c"}); ok {
			t.Fatal("exact count fail")
		}
	})
}
