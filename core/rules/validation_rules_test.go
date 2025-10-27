package rules

import (
	"testing"
)

func TestRequired(t *testing.T) {
	ctx := NewFieldContext()
	cb := Required[TestStruct]()
	ok, _ := cb(ctx, []string{"a"})
	if !ok {
		t.Fatalf("expected pass")
	}
	ok, _ = cb(ctx, []string{""})
	if ok {
		t.Fatalf("expected fail")
	}
}
