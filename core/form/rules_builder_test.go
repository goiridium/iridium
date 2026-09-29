package form_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/rules"
)

// Rules adds to the rules a field already has, like every other rule
// builder. It used to replace them, so a rule set earlier in the chain (by
// Email, a generated rule builder or an earlier Rules) silently stopped
// running and the field saved values it should refuse.
func TestRulesAddsToTheRulesAFieldHas(t *testing.T) {
	input := func() *components.InputResolvable[lengthLimitedModel, string] {
		return components.NewInputResolvable[lengthLimitedModel, string]("Code")
	}
	for name, tc := range map[string]struct {
		field field.IFormFieldResolvable[lengthLimitedModel]
		value string
	}{
		"Email then Rules":     {input().Email().Rules(rules.MaxLength(40)), "not an email"},
		"Uppercase then Rules": {input().Uppercase().Rules(rules.MaxLength(40)), "lower case"},
		"Rules then Rules":     {input().Rules(rules.Uppercase()).Rules(rules.MaxLength(40)), "lower case"},
		"text area":            {components.NewTextAreaResolvable[lengthLimitedModel, string]("Code").Uppercase().Rules(rules.MaxLength(40)), "lower case"},
		"custom field": {components.NewCustomResolvable[lengthLimitedModel]("Code").
			Component(templ.Raw(`<input name="Code">`)).
			Rules(rules.Uppercase()).
			Rules(rules.MaxLength(40)), "lower case"},
	} {
		t.Run(name, func(t *testing.T) {
			schema := []field.IFormFieldResolvable[lengthLimitedModel]{tc.field}
			response, rows := saveLengthLimited(t, schema, lengthLimitedModel{Code: "KEPT"}, url.Values{"Code": {tc.value}}, []string{"Code"})
			if response.Code != http.StatusUnprocessableEntity || rows[0].Code != "KEPT" {
				t.Fatalf("saving %q: status %d, stored %q; want 422 with the value refused by the earlier rule", tc.value, response.Code, rows[0].Code)
			}
		})
	}
}
