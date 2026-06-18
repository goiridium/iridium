package components

import (
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
)

type nullableSelectModel struct{}

func TestNullableMultipleSelectAllowsZeroOrManyOptions(t *testing.T) {
	selectField := NewSelectResolvable[nullableSelectModel, string]("headEnds").
		Nullable().
		Multiple().
		Options([]collections.Pair[string, string]{
			{Key: "east", Value: "East"},
			{Key: "west", Value: "West"},
		})

	if !selectField.NullableSingleBool.Get(nil) {
		t.Fatal("Multiple should preserve Nullable when it clones the select")
	}

	concrete := NewSelectConcrete("headEnds")
	concrete.ImplicitRulesBool = true
	concrete.MultipleBool = true
	concrete.NullableSingleBool = selectField.NullableSingleBool.Get(nil)
	concrete.MinCountInt = selectField.MinCountInt.Get(nil)
	concrete.OptionsMap = selectField.OptionsArr.Get(nil)

	for _, values := range [][]string{{""}, {"east"}, {"east", "west"}} {
		for _, rule := range concrete.GenerateImplicitRules() {
			if valid, messages := rule.Validate(nil, values); !valid {
				t.Fatalf("expected values %#v to be valid, got %v", values, messages)
			}
		}
	}
}

func TestNonNullableMultipleSelectStillRequiresOneOption(t *testing.T) {
	selectField := NewSelectResolvable[nullableSelectModel, string]("headEnds").
		Multiple().
		Options([]collections.Pair[string, string]{{Key: "east", Value: "East"}})
	concrete := NewSelectConcrete("headEnds")
	concrete.ImplicitRulesBool = true
	concrete.MultipleBool = true
	concrete.MinCountInt = selectField.MinCountInt.Get(nil)
	concrete.OptionsMap = selectField.OptionsArr.Get(nil)

	for _, rule := range concrete.GenerateImplicitRules() {
		if valid, _ := rule.Validate(nil, []string{""}); !valid {
			return
		}
	}
	t.Fatal("expected a non-nullable multiple select to require one option")
}
