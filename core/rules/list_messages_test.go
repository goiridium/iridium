package rules

import (
	"testing"
	"time"

	"github.com/goiridium/iridium/core/context/ctxrules"
)

// The rules that compare a value with a list spoke of "all values", whatever
// the field held and however short the list: a title that must not be
// "Untitled" answered "All values cannot be one of: Untitled". They speak of
// one value unless there are several, and name a list of one.
func TestAListMessageFitsWhatTheFieldHolds(t *testing.T) {
	day := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		rule   *Rule
		value  []string
		locale string
		want   string
	}{
		"in":                      {rule: In([]string{"red", "blue"}), value: []string{"green"}, want: "Must be one of: red, blue"},
		"in, one allowed":         {rule: In([]string{"red"}), value: []string{"green"}, want: "Must be red"},
		"in, several values":      {rule: In([]string{"red", "blue"}), value: []string{"red", "green"}, want: "All values must be one of: red, blue"},
		"in, by their labels":     {rule: In([]string{"1", "2"}, "Founders", "Research"), value: []string{"9"}, want: "Must be one of: Founders, Research"},
		"in, French":              {rule: In([]string{"rouge"}), value: []string{"vert"}, locale: "fr", want: "Doit être rouge"},
		"not in":                  {rule: NotIn([]string{"admin", "root"}), value: []string{"root"}, want: "Can't be one of: admin, root"},
		"not in, one disallowed":  {rule: NotIn([]string{"Untitled"}), value: []string{"Untitled"}, want: "Can't be Untitled"},
		"not in, several values":  {rule: NotIn([]string{"admin", "root"}), value: []string{"ann", "root"}, want: "All values cannot be one of: admin, root"},
		"not in, by their labels": {rule: NotIn([]string{"3"}, "Archived"), value: []string{"3"}, want: "Can't be Archived"},
		"InFn": {rule: InFn(func(ctxrules.ICtxRule) ([]string, bool) { return []string{"red"}, true }), value: []string{"green"},
			want: "Must be red"},
		"NotInFn": {rule: NotInFn(func(ctxrules.ICtxRule) ([]string, bool) { return []string{"Untitled"}, true }), value: []string{"Untitled"},
			want: "Can't be Untitled"},
		"dates": {rule: TimeInDates([]time.Time{day}), value: []string{"2026-01-03T00:00:00.000"}, want: "Must be 2026-01-02"},
	} {
		locale := c.locale
		if locale == "" {
			locale = "en"
		}
		if err := c.rule.Validate(localeFieldContext(locale), c.value); err == nil || err.Error() != c.want {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// A field that words "validation.in" itself has worded it for one value,
// several and a list of one, unless it words those too.
func TestAFieldsOwnListMessageCoversEveryWording(t *testing.T) {
	ctx := NewFieldContext()
	ctx.SetValidationMessages(map[string]string{
		"validation.in":         "Pick one of %s",
		"validation.not_in":     "Taken",
		"validation.not_in_one": "%s is taken",
	})
	for name, c := range map[string]struct {
		rule  *Rule
		value []string
		want  string
	}{
		"one allowed":         {In([]string{"red"}), []string{"green"}, "Pick one of red"},
		"several values":      {In([]string{"red", "blue"}), []string{"red", "green"}, "Pick one of red, blue"},
		"one disallowed":      {NotIn([]string{"root"}), []string{"root"}, "root is taken"},
		"several disallowed":  {NotIn([]string{"admin", "root"}), []string{"root"}, "Taken"},
		"none of its several": {NotIn([]string{"admin", "root"}), []string{"ann", "root"}, "Taken"},
	} {
		if err := c.rule.Validate(ctx, c.value); err == nil || err.Error() != c.want {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
