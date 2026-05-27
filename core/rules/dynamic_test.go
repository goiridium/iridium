package rules

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
)

func TestConditional(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("predicate true runs the wrapped rule", func(t *testing.T) {
		rule := Conditional(func(ctxRules.ICtxRule) bool { return true }, Email())
		if ok, _ := rule.ValidationCallback(ctx, []string{"not-an-email"}); ok {
			t.Error("Email should fail an invalid address when predicate is true")
		}
	})

	t.Run("predicate false skips the wrapped rule", func(t *testing.T) {
		rule := Conditional(func(ctxRules.ICtxRule) bool { return false }, Email())
		if ok, _ := rule.ValidationCallback(ctx, []string{"not-an-email"}); !ok {
			t.Error("Email should be skipped (pass) when predicate is false")
		}
	})
}

func TestConditional_DynamicRequired(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("required when predicate true", func(t *testing.T) {
		rule := Conditional(func(ctxRules.ICtxRule) bool { return true }, Required())
		if !rule.Required(ctx) {
			t.Error("expected dynamically-required when predicate is true")
		}
		// And it should enforce non-empty.
		if ok, _ := rule.ValidationCallback(ctx, []string{""}); ok {
			t.Error("expected empty value to fail a conditionally-required rule")
		}
	})

	t.Run("not required when predicate false", func(t *testing.T) {
		rule := Conditional(func(ctxRules.ICtxRule) bool { return false }, Required())
		if rule.Required(ctx) {
			t.Error("expected NOT required when predicate is false")
		}
		if ok, _ := rule.ValidationCallback(ctx, []string{""}); !ok {
			t.Error("empty value should pass when the required rule is skipped")
		}
	})
}

func TestDynamic_MetaRule(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("aggregates validation of resolved rules", func(t *testing.T) {
		rule := Dynamic(func(ctxRules.ICtxRule) []*Rule {
			return []*Rule{NotIn([]string{"root"}), MinLength(2)}
		})
		if ok, _ := rule.ValidationCallback(ctx, []string{"alice"}); !ok {
			t.Error("valid value should pass all dynamic rules")
		}
		if ok, _ := rule.ValidationCallback(ctx, []string{"root"}); ok {
			t.Error("value violating a dynamic rule should fail")
		}
	})

	t.Run("required is OR of resolved rules", func(t *testing.T) {
		withReq := Dynamic(func(ctxRules.ICtxRule) []*Rule { return []*Rule{Required()} })
		if !withReq.Required(ctx) {
			t.Error("expected required when a resolved rule is Required()")
		}
		noReq := Dynamic(func(ctxRules.ICtxRule) []*Rule { return []*Rule{MinLength(2)} })
		if noReq.Required(ctx) {
			t.Error("expected not-required when no resolved rule is Required()")
		}
	})

	t.Run("empty/nil rule list passes", func(t *testing.T) {
		rule := Dynamic(func(ctxRules.ICtxRule) []*Rule { return nil })
		if ok, _ := rule.ValidationCallback(ctx, []string{"anything"}); !ok {
			t.Error("no dynamic rules should mean the value passes")
		}
	})
}

func TestStaticRule_RequiredIgnoresCtx(t *testing.T) {
	ctx := NewFieldContext()
	// A plain static rule should still report its CurrentlyRequired flag.
	if !Required().Required(ctx) {
		t.Error("static Required() should report required")
	}
	if Email().Required(ctx) {
		t.Error("static Email() should not report required")
	}
}
