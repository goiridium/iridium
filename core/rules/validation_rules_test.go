package rules

import (
	"testing"
)

func TestRequired(t *testing.T) {
	ctx := NewFieldContext()
	cb := Required()
	ok, _ := cb.Validate(ctx, []string{"a"})
	if !ok {
		t.Fatalf("expected pass")
	}
	ok, _ = cb.Validate(ctx, []string{""})
	if ok {
		t.Fatalf("expected fail")
	}
}
