package form_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/rules"
)

// Accepted marks its field required but skipped an empty value, so a field
// that must be accepted ("type YES to confirm") saved with nothing in it.
func TestAcceptedRuleRefusesAnEmptyAnswer(t *testing.T) {
	for name, tc := range map[string]struct {
		value string
		want  int
	}{
		"left empty":   {"", http.StatusUnprocessableEntity},
		"answered yes": {"yes", http.StatusOK},
		"answered no":  {"no", http.StatusUnprocessableEntity},
	} {
		t.Run(name, func(t *testing.T) {
			schema := []field.IFormFieldResolvable[lengthLimitedModel]{
				components.NewInputResolvable[lengthLimitedModel, string]("Code").Rules(rules.Accepted()),
			}
			response, rows := saveLengthLimited(t, schema, lengthLimitedModel{}, url.Values{"Code": {tc.value}}, []string{"Code"})
			if response.Code != tc.want {
				t.Fatalf("Code=%q: status %d, stored %+v; want %d", tc.value, response.Code, rows[0], tc.want)
			}
		})
	}

	// Hidden, as a consent asked for on create only would be on edit, it
	// holds nothing back.
	t.Run("hidden and empty", func(t *testing.T) {
		schema := []field.IFormFieldResolvable[lengthLimitedModel]{
			components.NewInputResolvable[lengthLimitedModel, string]("Code"),
			components.NewInputResolvable[lengthLimitedModel, string]("Note").Hidden().Rules(rules.Accepted()),
		}
		response, rows := saveLengthLimited(t, schema, lengthLimitedModel{Code: "A1"}, url.Values{"Code": {"B2"}}, []string{"Code"})
		if response.Code != http.StatusOK || rows[0].Code != "B2" {
			t.Fatalf("status %d, stored %+v; want 200 with Code B2", response.Code, rows[0])
		}
	})
}
