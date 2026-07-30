package main

import (
	"strings"
	"testing"
)

func TestGenerateRuleMethodsSupportsComposedInlineFieldColumns(t *testing.T) {
	generated := generateRuleMethods(FieldConfig{
		Name:            "SelectColumn",
		RuleGroups:      []string{"general"},
		RuleTypeParams:  "T",
		RuleFieldPrefix: "SelectField.",
	})

	if !strings.Contains(generated, "SelectColumnResolvable[T]") {
		t.Fatal("expected generated methods to preserve the column's model type parameter")
	}
	if !strings.Contains(generated, "r.SelectField.ValidationRulesArr") {
		t.Fatal("expected generated rules to target the composed form field")
	}
	if !strings.Contains(generated, "r.SelectField.RequiredBool") {
		t.Fatal("expected generated required state to target the composed form field")
	}
}
