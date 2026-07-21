package components

import (
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/rules"
)

func TestSelectDisabledOptionsAreImplicitlyRejected(t *testing.T) {
	options := collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
		{Key: "active", Value: "Active"},
		{Key: "archived", Value: "Archived"},
	})

	tests := map[string][]rules.IRule{
		"custom": func() []rules.IRule {
			field := NewSelectConcrete("status")
			field.ImplicitRulesBool = true
			field.OptionsMap = options
			field.DisabledOptionKeysArr = []string{"archived"}
			return field.GenerateImplicitRules()
		}(),
		"native": func() []rules.IRule {
			field := NewSelectNativeConcrete("status")
			field.ImplicitRulesBool = true
			field.OptionsArr = options
			field.DisabledOptionKeysArr = []string{"archived"}
			return field.GenerateImplicitRules()
		}(),
	}

	for name, implicitRules := range tests {
		t.Run(name, func(t *testing.T) {
			for _, rule := range implicitRules {
				if err := rule.Validate(nil, []string{"active"}); err != nil {
					t.Fatalf("expected enabled option to pass implicit validation: %v", err)
				}
			}

			for _, rule := range implicitRules {
				if err := rule.Validate(nil, []string{"archived"}); err != nil {
					return
				}
			}
			t.Fatal("expected disabled option to fail implicit validation")
		})
	}
}
