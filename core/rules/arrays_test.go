package rules

import (
	"testing"
)

func TestArrayContains(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayContains("target")

	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "target", "b"}); err != nil {
		t.Fatal("expected pass")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c"}); err == nil {
		t.Fatal("expected fail")
	}
}

func TestArrayDoesntContain(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayDoesntContain("target")

	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "target", "b"}); err == nil {
		t.Fatal("expected pass")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c"}); err != nil {
		t.Fatal("expected fail")
	}
}

func TestArrayDistinct(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayDistinct()

	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c"}); err != nil {
		t.Fatal("expected pass with unique values")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "a"}); err == nil {
		t.Fatal("expected fail with duplicates")
	}
	// Verifies TrimSpace and empty check logic
	if err := rule.ValidationCallback(ctx.Rule(), []string{"a ", " ", "b", ""}); err != nil {
		t.Fatal("expected pass with empty/whitespace strings ignored")
	}
}

func TestArrayCountBetween(t *testing.T) {
	ctx := NewFieldContext()
	rule := ArrayCountBetween(2, 4)

	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c"}); err != nil {
		t.Fatal("expected pass with 3 items")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"a"}); err == nil {
		t.Fatal("expected fail with 1 item")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c", "d", "e"}); err == nil {
		t.Fatal("expected fail with 5 items")
	}
}

func TestArrayCounts(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("MinCount", func(t *testing.T) {
		rule := ArrayMinCount(2)
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c"}); err != nil {
			t.Fatal("min count pass")
		}
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", ""}); err == nil {
			t.Fatal("min count should fail with 1 non-empty")
		}
	})

	t.Run("MaxCount", func(t *testing.T) {
		rule := ArrayMaxCount(2)
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b"}); err != nil {
			t.Fatal("max count pass")
		}
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c"}); err == nil {
			t.Fatal("max count fail")
		}
	})

	t.Run("ExactCount", func(t *testing.T) {
		rule := ArrayCount(3)
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "c"}); err != nil {
			t.Fatal("exact count pass")
		}
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b"}); err == nil {
			t.Fatal("exact count fail")
		}
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b", "", "", "c"}); err == nil {
			t.Fatal("exact count fail")
		}
	})
}
