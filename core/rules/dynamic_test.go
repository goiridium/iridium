package rules

import (
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"testing"
)

func TestInFn(t *testing.T) {
	ctx := NewFieldContext()
	rule := InFn(func(ctxRules.ICtxRule) ([]string, bool) { return []string{"red", "blue"}, true })

	if ok, _ := rule.ValidationCallback(ctx, []string{"red"}); !ok {
		t.Error("expected allowed value to pass")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"green"}); ok {
		t.Error("expected disallowed value to fail")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{""}); !ok {
		t.Error("empty values should be skipped")
	}
}

func TestInFn_RunFalseSkips(t *testing.T) {
	ctx := NewFieldContext()
	// run=false must skip the rule entirely, even for a value that would fail.
	rule := InFn(func(ctxRules.ICtxRule) ([]string, bool) { return []string{"red"}, false })
	if ok, _ := rule.ValidationCallback(ctx, []string{"green"}); !ok {
		t.Error("run=false should skip the rule (value passes)")
	}
}

func TestNotInFn(t *testing.T) {
	ctx := NewFieldContext()
	rule := NotInFn(func(ctxRules.ICtxRule) ([]string, bool) { return []string{"admin", "root"}, true })

	if ok, _ := rule.ValidationCallback(ctx, []string{"alice"}); !ok {
		t.Error("expected non-disallowed value to pass")
	}
	if ok, msgs := rule.ValidationCallback(ctx, []string{"root"}); ok {
		t.Error("expected disallowed value to fail")
	} else if len(msgs) == 0 {
		t.Error("expected a validation message on failure")
	}
}

func TestInFn_DynamicallyResolvesEachCall(t *testing.T) {
	ctx := NewFieldContext()
	allowed := []string{"a"}
	rule := InFn(func(ctxRules.ICtxRule) ([]string, bool) { return allowed, true })

	if ok, _ := rule.ValidationCallback(ctx, []string{"b"}); ok {
		t.Error("'b' should fail while only 'a' is allowed")
	}
	allowed = []string{"a", "b"}
	if ok, _ := rule.ValidationCallback(ctx, []string{"b"}); !ok {
		t.Error("'b' should pass after the allowed set changed")
	}
}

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
