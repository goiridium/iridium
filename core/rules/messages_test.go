package rules

import (
	"testing"
)

// A field words a rule's message itself by the message's catalogue key; the
// rule's arguments fill it as they fill the catalogue's, and keys the field
// doesn't list keep the catalogue's wording.
func TestFieldValidationMessagesReplaceTheCatalogues(t *testing.T) {
	ctx := NewFieldContext()
	ctx.SetValidationMessages(map[string]string{
		"validation.required":       "Every product needs a SKU",
		"validation.max_length":     "A SKU has at most %d characters",
		"validation.length_between": "Between {0} and {1}, please",
	})

	cases := []struct {
		name string
		rule *Rule
		want string
	}{
		{"plain", Required(), "Every product needs a SKU"},
		{"fmt verb", MaxLength(3), "A SKU has at most 3 characters"},
		{"indexed placeholders", LengthBetween(5, 6), "Between 5 and 6, please"},
	}
	for _, c := range cases {
		value := []string{"abcd"}
		if c.name == "plain" {
			value = nil
		}
		err := c.rule.Validate(ctx.Rule(), value)
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}

	// MinLength isn't listed: the catalogue's message stands.
	if err := MinLength(9).Validate(ctx.Rule(), []string{"abcd"}); err == nil || err.Error() != "Minimum length is 9 characters" {
		t.Errorf("unlisted key: got %v, want the catalogue's message", err)
	}
}

// An empty message, or one of only spaces, keeps the catalogue's; so does a
// context that gives no messages, such as a rule called on its own.
func TestEmptyValidationMessagesKeepTheCatalogues(t *testing.T) {
	ctx := NewFieldContext()
	ctx.SetValidationMessages(map[string]string{"validation.required": "  "})
	if err := Required().Validate(ctx.Rule(), nil); err == nil || err.Error() != "This field is required" {
		t.Errorf("blank message: got %v, want the catalogue's message", err)
	}
	if got := Message(NewFieldContext(), "validation.required"); got != "This field is required" {
		t.Errorf("no messages: got %q", got)
	}
	if got := Message(nil, "validation.required"); got != "This field is required" {
		t.Errorf("no context: got %q", got)
	}
}

// A field's message is filled with no more of the rule's arguments than it
// takes, so wording that leaves a number out reads cleanly, with no
// "%!(EXTRA ...)".
func TestValidationMessagesTakeOnlyTheArgumentsTheyUse(t *testing.T) {
	for _, c := range []struct {
		message string
		args    []any
		want    string
	}{
		{"Too long", []any{12}, "Too long"},
		{"At most %d", []any{12, 40}, "At most 12"},
		{"100%% sure, at most %d", []any{12}, "100% sure, at most 12"},
		{"{1} then {0}", []any{"a", "b"}, "b then a"},
		{"{0} and {2}", []any{"a"}, "a and {2}"},
		{"%[2]d before %[1]d", []any{1, 2}, "2 before 1"},
		{"No args", nil, "No args"},
	} {
		if got := formatMessage(c.message, c.args...); got != c.want {
			t.Errorf("formatMessage(%q, %v) = %q, want %q", c.message, c.args, got, c.want)
		}
	}
}
