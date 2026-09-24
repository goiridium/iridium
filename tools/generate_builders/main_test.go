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

// TestGeneratedBuildersAreUpToDate fails when a generated block differs from
// the generator's output: either a hand edit inside the block (which the next
// `go generate` would erase) or a template change that was never regenerated.
func TestGeneratedBuildersAreUpToDate(t *testing.T) {
	t.Chdir("../..")
	stale, err := staleFiles(builderConfigs())
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) > 0 {
		t.Fatalf("generated builders are out of date; run `go generate ./...` and move any hand-written code out of the generated block:\n  %s", strings.Join(stale, "\n  "))
	}
}
