package rules

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func TestSingle(t *testing.T) {
	ctx := NewFieldContext()
	rule := Single()

	t.Run("Two values provided", func(t *testing.T) {
		if ok, _ := rule.ValidationCallback(ctx, []string{"a", "b"}); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("One empty value provided", func(t *testing.T) {
		if ok, _ := rule.ValidationCallback(ctx, []string{""}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Many empties and a single non-empty", func(t *testing.T) {
		if ok, _ := rule.ValidationCallback(ctx, []string{"", "", "a"}); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("A single value", func(t *testing.T) {
		if ok, _ := rule.ValidationCallback(ctx, []string{"a"}); !ok {
			t.Fatal("expected pass")
		}
	})
}

func TestRequired(t *testing.T) {
	ctx := NewFieldContext()
	cb := Required()

	t.Run("Value is set", func(t *testing.T) {
		if ok, _ := cb.ValidationCallback(ctx, []string{"a"}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Value array is many empty", func(t *testing.T) {
		if ok, _ := cb.ValidationCallback(ctx, make([]string, 5)); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Value array is a single empty", func(t *testing.T) {
		if ok, _ := cb.Validate(ctx, []string{""}); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Value array is a single non-empty, rest are empties", func(t *testing.T) {
		x := make([]string, 5)
		x[3] = "a"
		if ok, _ := cb.Validate(ctx, x); ok {
			t.Fatal("expected fail")
		}
	})
}

func TestRequiredIf(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{
		"fieldOne": {"b"},
	})

	t.Run("Field is not-empty and condition for required met", func(t *testing.T) {
		rule := RequiredIf("fieldOne", []string{"b"})
		if ok, _ := rule.Validate(ctx, []string{"a"}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Field is empty and condition for required met", func(t *testing.T) {
		rule := RequiredIf("fieldOne", []string{"b"})
		if ok, _ := rule.Validate(ctx, []string{""}); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Field is empty and condition for required not met", func(t *testing.T) {
		rule := RequiredIf("fieldOne", []string{"c"})
		if ok, _ := rule.Validate(ctx, []string{""}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Field is not-empty and condition for required not met", func(t *testing.T) {
		rule := RequiredIf("fieldOne", []string{"c"})
		if ok, _ := rule.Validate(ctx, []string{"a"}); !ok {
			t.Fatal("expected pass")
		}
	})
}

func TestRequiredWith(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{
		"fieldOne":   {"b"},
		"fieldTwo":   {},
		"fieldThree": {"c"},
	})

	t.Run("Has required field, but value is empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{"fieldOne"}).Validate(ctx, []string{""}); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Has required field, but value is non-empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{"fieldOne"}).Validate(ctx, []string{"a"}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Required field list is empty, value is empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{""}).Validate(ctx, []string{""}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Required field list is empty, value is non-empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{""}).Validate(ctx, []string{"a", "b"}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("One field is empty, the other is not - value is non-empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{"fieldOne", "fieldTwo"}).Validate(ctx, []string{"a", "b"}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("One field is empty, the other is not - value is empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{"fieldOne", "fieldTwo"}).Validate(ctx, []string{}); ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Required field is empty, value is empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{"fieldTwo"}).Validate(ctx, []string{}); !ok {
			t.Fatal("expected pass")
		}
	})

	t.Run("Required field is empty, value is not-empty", func(t *testing.T) {
		if ok, _ := RequiredWith([]string{"fieldTwo"}).Validate(ctx, []string{"a"}); !ok {
			t.Fatal("expected pass")
		}
	})
}

func TestProhibited(t *testing.T) {
	ctx := NewFieldContext()
	rule := Prohibited()

	t.Run("Length is empty", func(t *testing.T) {
		if ok, _ := rule.Validate(ctx, []string{}); !ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("All empty values", func(t *testing.T) {
		x := make([]string, 5)
		if ok, _ := rule.Validate(ctx, x); !ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Non-empty values", func(t *testing.T) {
		if ok, _ := rule.Validate(ctx, []string{"a"}); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Mix of empty and non-empty values", func(t *testing.T) {
		x := make([]string, 5)
		x[1] = "a"
		x[4] = "a"
		if ok, _ := rule.Validate(ctx, x); ok {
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
		if ok, _ := Prohibits("empty").Validate(ctx, []string{"a"}); !ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Other field is empty, current field has no value", func(t *testing.T) {
		if ok, _ := Prohibits("empty").Validate(ctx, []string{""}); !ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Other field is NOT empty, current field has no value", func(t *testing.T) {
		if ok, _ := Prohibits("filled").Validate(ctx, []string{""}); !ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Other field is NOT empty, current field has value", func(t *testing.T) {
		if ok, _ := Prohibits("filled").Validate(ctx, []string{"a"}); ok {
			t.Fatal("expected pass")
		}
	})
}

func TestMaxLength(t *testing.T) {
	t.Run("All below or at length count", func(t *testing.T) {
		if passed, _ := MaxLength(2).Validate(nil, []string{"a"}); !passed {
			t.Fatal("max length failed")
		}
		if passed, _ := MaxLength(2).Validate(nil, []string{"a", "ab", "", "🤣😮"}); !passed {
			t.Fatal("max length failed")
		}
	})
	t.Run("All above length count", func(t *testing.T) {
		if passed, _ := MaxLength(2).Validate(nil, []string{"aasdawdawdawd"}); passed {
			t.Fatal("expected failure")
		}
		if passed, _ := MaxLength(2).Validate(nil, []string{"a323f", "abasd", "vvs", "sa🤣😮"}); passed {
			t.Fatal("expected failure")
		}
	})
	t.Run("One is above length count", func(t *testing.T) {
		if passed, _ := MaxLength(2).Validate(nil, []string{"aa", "b", "TOOLONG", "cc"}); passed {
			t.Fatal("expected failure")
		}
	})
	t.Run("True rune count", func(t *testing.T) {
		if passed, _ := MaxLength(1).Validate(nil, []string{"💍"}); !passed {
			t.Fatal("max length failed")
		}
	})
	t.Run("Empty values are ignored", func(t *testing.T) {
		if passed, _ := MaxLength(2).Validate(nil, []string{""}); !passed {
			t.Fatal("expected pass")
		}
	})
}

func TestMinLength(t *testing.T) {
	t.Run("All at or above length count", func(t *testing.T) {
		if passed, _ := MinLength(2).Validate(nil, []string{"ab"}); !passed {
			t.Fatal("max length failed")
		}
		if passed, _ := MinLength(2).Validate(nil, []string{"ab", "abc", "abdefe", "🤣😮"}); !passed {
			t.Fatal("max length failed")
		}
	})
	t.Run("All below length count", func(t *testing.T) {
		if passed, _ := MinLength(3).Validate(nil, []string{"ab"}); passed {
			t.Fatal("expected failure")
		}
		if passed, _ := MinLength(3).Validate(nil, []string{"a", "ab", "", "🤣😮"}); passed {
			t.Fatal("expected failure")
		}
	})
	t.Run("One is below length count", func(t *testing.T) {
		if passed, _ := MinLength(2).Validate(nil, []string{"aa", "bbv", "aaaw", "c"}); passed {
			t.Fatal("expected failure")
		}
	})
	t.Run("Empty values are ignored", func(t *testing.T) {
		if passed, _ := MinLength(2).Validate(nil, []string{""}); !passed {
			t.Fatal("expected pass")
		}
	})
}

func TestExactLength(t *testing.T) {
	ctx := NewFieldContext()
	rule := ExactLength(2)

	t.Run("Matches length or all values", func(t *testing.T) {
		if ok, _ := rule.ValidationCallback(ctx, []string{"ab", "bb"}); !ok {
			t.Fatal("Expected pass")
		}
	})

	t.Run("One value does not match", func(t *testing.T) {
		if ok, _ := rule.ValidationCallback(ctx, []string{"ab", "bbv"}); ok {
			t.Fatal("Expected fail")
		}
	})

	t.Run("True rune count", func(t *testing.T) {
		if ok, _ := rule.ValidationCallback(nil, []string{"🫡z"}); !ok {
			t.Fatal("length between failed")
		}
	})

	t.Run("Empty values are ignored", func(t *testing.T) {
		if ok, _ := rule.Validate(ctx, []string{}); !ok {
			t.Fatal("Expected pass")
		}
	})
}

func TestLengthBetween(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		if passed, _ := LengthBetween(1, 2).Validate(nil, []string{"a"}); !passed {
			t.Fatal("length between failed")
		}
	})
	t.Run("True rune count", func(t *testing.T) {
		if passed, _ := LengthBetween(1, 1).Validate(nil, []string{"🤘"}); !passed {
			t.Fatal("length between failed")
		}
	})
	t.Run("Empty values are ignored", func(t *testing.T) {
		if ok, _ := LengthBetween(1, 2).Validate(nil, []string{}); !ok {
			t.Fatal("Expected pass")
		}
	})
}

func TestBail(t *testing.T) {
	var out string
	ruleOne := &CustomRule[string]{
		ValidationCallback: func(ctx *ctxForm.Field[string], value []string) (bool, []string) {
			out += value[0]
			return true, nil
		},
	}
	ruleTwo := &CustomRule[string]{
		ValidationCallback: func(ctx *ctxForm.Field[string], value []string) (bool, []string) {
			out += value[0]
			return true, nil
		},
	}
	ruleThree := &CustomRule[string]{
		ValidationCallback: func(ctx *ctxForm.Field[string], value []string) (bool, []string) {
			return false, []string{"aa"}
		},
	}
	t.Run("Test that all rules run", func(t *testing.T) {
		out = ""
		expectedOut := "aa"

		if ok, _ := Bail(ruleOne, ruleTwo).Validate(&ctxForm.Field[string]{}, []string{"a"}); !ok {
			t.Fatal("expected pass in bail command")
		}
		if out != expectedOut {
			t.Fatalf("expected %s, got %s", expectedOut, out)
		}
	})
	t.Run("Test that all rules run", func(t *testing.T) {
		out = ""
		expectedOut := "a"

		if ok, _ := Bail(ruleOne, ruleThree, ruleTwo).Validate(&ctxForm.Field[string]{}, []string{"a"}); ok {
			t.Fatal("expected failure in bail command")
		}
		if out != expectedOut {
			t.Fatalf("expected %s, got %s", expectedOut, out)
		}
	})
	t.Run("Empty bail command", func(t *testing.T) {
		if ok, _ := Bail().Validate(&ctxForm.Field[string]{}, []string{"a"}); !ok {
			t.Fatal("expected pass")
		}
	})
}

func TestIs(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("Lengths are different", func(t *testing.T) {
		x := make([]string, 1)
		y := make([]string, 2)
		if ok, _ := Is(x).Validate(ctx, y); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Values are not identical", func(t *testing.T) {
		x := []string{"a"}
		y := []string{"a", "c"}
		if ok, _ := Is(x).Validate(ctx, y); ok {
			t.Fatal("expected fail")
		}
	})

	t.Run("Values are identical", func(t *testing.T) {
		x := []string{"a"}
		y := []string{"a"}
		if ok, _ := Is(x).Validate(ctx, y); !ok {
			t.Fatal("expected pass")
		}
	})
}
