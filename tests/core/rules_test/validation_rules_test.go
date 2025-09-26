package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

func TestRequired(t *testing.T) {
	cb := rules.Required[*testCtx]()
	ok, _ := cb(&testCtx{}, []string{"a"})
	if !ok {
		t.Fatalf("expected pass")
	}
	ok, _ = cb(&testCtx{}, []string{""})
	if ok {
		t.Fatalf("expected fail")
	}
}
