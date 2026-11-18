package rules

import "testing"

func TestWithoutRequiredDropsOnlyTheRuleRequiredMade(t *testing.T) {
	required := Required()
	accepted := Accepted()
	email := Email()
	kept := WithoutRequired([]*Rule{required, email, accepted})
	if len(kept) != 2 || kept[0] != email || kept[1] != accepted {
		t.Fatalf("WithoutRequired kept %v, want the email and accepted rules", kept)
	}
}
