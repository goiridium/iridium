package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

func TestRequired(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Required[TestStruct]()
	ok, _ := cb(ctx, []string{"a"})
	if !ok {
		t.Fatalf("expected pass")
	}
	ok, _ = cb(ctx, []string{""})
	if ok {
		t.Fatalf("expected fail")
	}
}
