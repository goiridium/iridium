package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
)

func TestSingle(t *testing.T) {
	ctx := NewFieldContext()
	rule := Single()

	t.Run("Two values provided", func(t *testing.T) {
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a", "b"}); err == nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("One empty value provided", func(t *testing.T) {
		if err := rule.ValidationCallback(ctx.Rule(), []string{""}); err != nil {
			t.Fatal("expected pass")
		}
	})

	t.Run("Many empties and a single non-empty", func(t *testing.T) {
		if err := rule.ValidationCallback(ctx.Rule(), []string{"", "", "a"}); err == nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("A single value", func(t *testing.T) {
		if err := rule.ValidationCallback(ctx.Rule(), []string{"a"}); err != nil {
			t.Fatal("expected pass")
		}
	})
}

func TestRequired(t *testing.T) {
	ctx := NewFieldContext()
	cb := Required()

	t.Run("Value is set", func(t *testing.T) {
		if err := cb.ValidationCallback(ctx.Rule(), []string{"a"}); err != nil {
			t.Fatal("expected pass")
		}
	})

	t.Run("Value array is many empty", func(t *testing.T) {
		if err := cb.ValidationCallback(ctx.Rule(), make([]string, 5)); err == nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Value array is a single empty", func(t *testing.T) {
		if err := cb.Validate(ctx.Rule(), []string{""}); err == nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Value array is a single non-empty, rest are empties", func(t *testing.T) {
		x := make([]string, 5)
		x[3] = "a"
		if err := cb.Validate(ctx.Rule(), x); err == nil {
			t.Fatal("expected fail")
		}
	})
}

func TestProhibited(t *testing.T) {
	ctx := NewFieldContext()
	rule := Prohibited()

	t.Run("Length is empty", func(t *testing.T) {
		if err := rule.Validate(ctx.Rule(), []string{}); err != nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("All empty values", func(t *testing.T) {
		x := make([]string, 5)
		if err := rule.Validate(ctx.Rule(), x); err != nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Non-empty values", func(t *testing.T) {
		if err := rule.Validate(ctx.Rule(), []string{"a"}); err == nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Mix of empty and non-empty values", func(t *testing.T) {
		x := make([]string, 5)
		x[1] = "a"
		x[4] = "a"
		if err := rule.Validate(ctx.Rule(), x); err == nil {
			t.Fatal("expected fail")
		}
	})
}

func TestProhibits(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{
		"filled": {"b"},
		"empty":  {""},
	})

	t.Run("Other field is empty, current field has value", func(t *testing.T) {
		if err := Prohibits("empty").Validate(ctx.Rule(), []string{"a"}); err != nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Other field is empty, current field has no value", func(t *testing.T) {
		if err := Prohibits("empty").Validate(ctx.Rule(), []string{""}); err != nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Other field is NOT empty, current field has no value", func(t *testing.T) {
		if err := Prohibits("filled").Validate(ctx.Rule(), []string{""}); err != nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Other field is NOT empty, current field has value", func(t *testing.T) {
		if err := Prohibits("filled").Validate(ctx.Rule(), []string{"a"}); err == nil {
			t.Fatal("expected pass")
		}
	})
}

func TestMaxLength(t *testing.T) {
	t.Run("All below or at length count", func(t *testing.T) {
		if err := MaxLength(2).Validate(nil, []string{"a"}); err != nil {
			t.Fatal("max length failed")
		}
		if err := MaxLength(2).Validate(nil, []string{"a", "ab", "", "🤣😮"}); err != nil {
			t.Fatal("max length failed")
		}
	})
	t.Run("All above length count", func(t *testing.T) {
		if err := MaxLength(2).Validate(nil, []string{"aasdawdawdawd"}); err == nil {
			t.Fatal("expected failure")
		}
		if err := MaxLength(2).Validate(nil, []string{"a323f", "abasd", "vvs", "sa🤣😮"}); err == nil {
			t.Fatal("expected failure")
		}
	})
	t.Run("One is above length count", func(t *testing.T) {
		if err := MaxLength(2).Validate(nil, []string{"aa", "b", "TOOLONG", "cc"}); err == nil {
			t.Fatal("expected failure")
		}
	})
	t.Run("True rune count", func(t *testing.T) {
		if err := MaxLength(1).Validate(nil, []string{"💍"}); err != nil {
			t.Fatal("max length failed")
		}
	})
	t.Run("Empty values are ignored", func(t *testing.T) {
		if err := MaxLength(2).Validate(nil, []string{""}); err != nil {
			t.Fatal("expected pass")
		}
	})
}

func TestInFn(t *testing.T) {
	ctx := NewFieldContext()
	rule := InFn(func(ctxrules.ICtxRule) ([]string, bool) { return []string{"red", "blue"}, true })

	if err := rule.ValidationCallback(ctx.Rule(), []string{"red"}); err != nil {
		t.Error("expected allowed value to pass")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"green"}); err == nil {
		t.Error("expected disallowed value to fail")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{""}); err != nil {
		t.Error("empty values should be skipped")
	}
}

func TestInFn_RunFalseSkips(t *testing.T) {
	ctx := NewFieldContext()
	// run=false must skip the rule entirely, even for a value that would fail.
	rule := InFn(func(ctxrules.ICtxRule) ([]string, bool) { return []string{"red"}, false })
	if err := rule.ValidationCallback(ctx.Rule(), []string{"green"}); err != nil {
		t.Error("run=false should skip the rule (value passes)")
	}
}

func TestNotInFn(t *testing.T) {
	ctx := NewFieldContext()
	rule := NotInFn(func(ctxrules.ICtxRule) ([]string, bool) { return []string{"admin", "root"}, true })

	if err := rule.ValidationCallback(ctx.Rule(), []string{"alice"}); err != nil {
		t.Error("expected non-disallowed value to pass")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"root"}); err == nil {
		t.Error("expected disallowed value to fail")
	} else if len(err.Error()) == 0 {
		t.Error("expected a validation message on failure")
	}
}

func TestInFn_DynamicallyResolvesEachCall(t *testing.T) {
	ctx := NewFieldContext()
	allowed := []string{"a"}
	rule := InFn(func(ctxrules.ICtxRule) ([]string, bool) { return allowed, true })

	if err := rule.ValidationCallback(ctx.Rule(), []string{"b"}); err == nil {
		t.Error("'b' should fail while only 'a' is allowed")
	}
	allowed = []string{"a", "b"}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"b"}); err != nil {
		t.Error("'b' should pass after the allowed set changed")
	}
}

func TestMinLength(t *testing.T) {
	t.Run("All at or above length count", func(t *testing.T) {
		if err := MinLength(2).Validate(nil, []string{"ab"}); err != nil {
			t.Fatal("max length failed")
		}
		if err := MinLength(2).Validate(nil, []string{"ab", "abc", "abdefe", "🤣😮"}); err != nil {
			t.Fatal("max length failed")
		}
	})
	t.Run("All below length count", func(t *testing.T) {
		if err := MinLength(3).Validate(nil, []string{"ab"}); err == nil {
			t.Fatal("expected failure")
		}
		if err := MinLength(3).Validate(nil, []string{"a", "ab", "", "🤣😮"}); err == nil {
			t.Fatal("expected failure")
		}
	})
	t.Run("One is below length count", func(t *testing.T) {
		if err := MinLength(2).Validate(nil, []string{"aa", "bbv", "aaaw", "c"}); err == nil {
			t.Fatal("expected failure")
		}
	})
	t.Run("Empty values are ignored", func(t *testing.T) {
		if err := MinLength(2).Validate(nil, []string{""}); err != nil {
			t.Fatal("expected pass")
		}
	})
}

func TestExactLength(t *testing.T) {
	ctx := NewFieldContext()
	rule := ExactLength(2)

	t.Run("Matches length or all values", func(t *testing.T) {
		if err := rule.ValidationCallback(ctx.Rule(), []string{"ab", "bb"}); err != nil {
			t.Fatal("Expected pass")
		}
	})

	t.Run("One value does not match", func(t *testing.T) {
		if err := rule.ValidationCallback(ctx.Rule(), []string{"ab", "bbv"}); err == nil {
			t.Fatal("Expected fail")
		}
	})

	t.Run("True rune count", func(t *testing.T) {
		if err := rule.ValidationCallback(nil, []string{"🫡z"}); err != nil {
			t.Fatal("length between failed")
		}
	})

	t.Run("Empty values are ignored", func(t *testing.T) {
		if err := rule.Validate(ctx.Rule(), []string{}); err != nil {
			t.Fatal("Expected pass")
		}
	})
}

// Only an empty value is absent. The length and count rules used to skip any
// value that was only whitespace, so 50 spaces passed MaxLength(5) and were
// stored.
func TestLengthAndCountRulesCountWhitespace(t *testing.T) {
	ctx := NewFieldContext()
	spaces := strings.Repeat(" ", 50)
	blanks := slices.Repeat([]string{" "}, 10)
	for name, tc := range map[string]struct {
		rule  *Rule
		value []string
	}{
		"MaxLength(5): 50 spaces":                {MaxLength(5), []string{spaces}},
		"MaxLength(5): 50 tabs":                  {MaxLength(5), []string{strings.Repeat("\t", 50)}},
		"MinLength(3): two spaces":               {MinLength(3), []string{"  "}},
		"ExactLength(3): 50 newlines":            {ExactLength(3), []string{strings.Repeat("\n", 50)}},
		"LengthBetween(0, 5): 50 spaces":         {LengthBetween(0, 5), []string{spaces}},
		"ArrayMaxCount(5): 10 blank entries":     {ArrayMaxCount(5), blanks},
		"ArrayCountBetween(0, 5): 10 blanks":     {ArrayCountBetween(0, 5), blanks},
		"ArrayMinCount(3): one entry, two empty": {ArrayMinCount(3), []string{"a", "", ""}},
	} {
		if err := tc.rule.ValidationCallback(ctx.Rule(), tc.value); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	for name, tc := range map[string]struct {
		rule  *Rule
		value []string
	}{
		"MinLength(3): empty":               {MinLength(3), []string{""}},
		"ExactLength(3): empty":             {ExactLength(3), []string{""}},
		"LengthBetween(2, 5): empty":        {LengthBetween(2, 5), []string{""}},
		"MaxLength(5): five spaces":         {MaxLength(5), []string{"     "}},
		"ArrayMaxCount(2): empty sentinels": {ArrayMaxCount(2), []string{"a", "", "", ""}},
	} {
		if err := tc.rule.ValidationCallback(ctx.Rule(), tc.value); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A minimum count asks for entries that are there, and Required treats a
// value of only whitespace as missing, so blank entries do not meet it; a
// maximum limits every entry that would be stored.
func TestArrayMinimumsCountOnlyFilledEntries(t *testing.T) {
	ctx := NewFieldContext()
	for name, tc := range map[string]struct {
		rule  *Rule
		value []string
	}{
		"ArrayMinCount(2): two blanks":               {ArrayMinCount(2), []string{" ", "\t", ""}},
		"ArrayMinCount(2): one entry and a blank":    {ArrayMinCount(2), []string{"a", " "}},
		"ArrayCountBetween(2, 5): two blanks":        {ArrayCountBetween(2, 5), []string{" ", "\t"}},
		"ArrayCountBetween(0, 2): three blank lines": {ArrayCountBetween(0, 2), []string{"\n", "\n", "\n"}},
	} {
		if err := tc.rule.ValidationCallback(ctx.Rule(), tc.value); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := ArrayCountBetween(2, 3).ValidationCallback(ctx.Rule(), []string{"a", " b ", "", " "}); err != nil {
		t.Errorf("ArrayCountBetween(2, 3) with two entries, a blank and an empty one: %v", err)
	}
}

func TestLengthBetween(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		if err := LengthBetween(1, 2).Validate(nil, []string{"a"}); err != nil {
			t.Fatal("length between failed")
		}
	})
	t.Run("True rune count", func(t *testing.T) {
		if err := LengthBetween(1, 1).Validate(nil, []string{"🤘"}); err != nil {
			t.Fatal("length between failed")
		}
	})
	t.Run("Empty values are ignored", func(t *testing.T) {
		if err := LengthBetween(1, 2).Validate(nil, []string{}); err != nil {
			t.Fatal("Expected pass")
		}
	})
}

func TestBail(t *testing.T) {
	var out string
	ruleOne := &CustomRule[string]{
		ValueValidationCallback: func(ctx *ctxform.Field[string], value []string) error {
			out += value[0]
			return nil
		},
	}
	ruleTwo := &CustomRule[string]{
		ValueValidationCallback: func(ctx *ctxform.Field[string], value []string) error {
			out += value[0]
			return nil
		},
	}
	ruleThree := &CustomRule[string]{
		ValueValidationCallback: func(ctx *ctxform.Field[string], value []string) error {
			return NewValidationError("aa")
		},
	}
	t.Run("Test that all rules run", func(t *testing.T) {
		out = ""
		expectedOut := "aa"

		if err := Bail(ruleOne, ruleTwo).Validate((&ctxform.Field[string]{}).Rule(), []string{"a"}); err != nil {
			t.Fatal("expected pass in bail command")
		}
		if out != expectedOut {
			t.Fatalf("expected %s, got %s", expectedOut, out)
		}
	})
	t.Run("Test that all rules run", func(t *testing.T) {
		out = ""
		expectedOut := "a"

		if err := Bail(ruleOne, ruleThree, ruleTwo).Validate((&ctxform.Field[string]{}).Rule(), []string{"a"}); err == nil {
			t.Fatal("expected failure in bail command")
		}
		if out != expectedOut {
			t.Fatalf("expected %s, got %s", expectedOut, out)
		}
	})
	t.Run("Empty bail command", func(t *testing.T) {
		if err := Bail().Validate((&ctxform.Field[string]{}).Rule(), []string{"a"}); err != nil {
			t.Fatal("expected pass")
		}
	})
}

func TestIs(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("Lengths are different", func(t *testing.T) {
		x := make([]string, 1)
		y := make([]string, 2)
		if err := Is(x).Validate(ctx.Rule(), y); err == nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Values are not identical", func(t *testing.T) {
		x := []string{"a"}
		y := []string{"a", "c"}
		if err := Is(x).Validate(ctx.Rule(), y); err == nil {
			t.Fatal("expected fail")
		}
	})

	t.Run("Values are identical", func(t *testing.T) {
		x := []string{"a"}
		y := []string{"a"}
		if err := Is(x).Validate(ctx.Rule(), y); err != nil {
			t.Fatal("expected pass")
		}
	})
}
