package formstate_test

import (
	"errors"
	"testing"

	"github.com/goiridium/iridium/core/formstate"
)

func TestValidateSubmittedValuesEnforcesCompleteBodyBounds(t *testing.T) {
	tests := []struct {
		name   string
		values map[string][]string
		limits formstate.Limits
	}{
		{name: "field count", values: map[string][]string{"one": {"1"}, "two": {"2"}}, limits: func() formstate.Limits { limits := formstate.DefaultLimits(); limits.MaxFields = 1; return limits }()},
		{name: "repeated values", values: map[string][]string{"tags": {"one", "two"}}, limits: func() formstate.Limits {
			limits := formstate.DefaultLimits()
			limits.MaxValuesPerField = 1
			return limits
		}()},
		{name: "field name", values: map[string][]string{"long": {"value"}}, limits: func() formstate.Limits { limits := formstate.DefaultLimits(); limits.MaxStringBytes = 3; return limits }()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := formstate.ValidateSubmittedValues(test.values, test.limits); !errors.Is(err, formstate.ErrTooLarge) {
				t.Fatalf("expected bounded submission failure, got %v", err)
			}
		})
	}
}

// A value over the limit refused the whole form: it is refused on its field,
// which the limits' TooLong finds, counting bytes.
func TestAValueOverTheLimitDoesNotRefuseTheForm(t *testing.T) {
	limits := formstate.DefaultLimits()
	limits.MaxStringBytes = 5
	if err := formstate.ValidateSubmittedValues(map[string][]string{"notes": {"too long"}}, limits); err != nil {
		t.Fatalf("a long value refused the form: %v", err)
	}
	for value, tooLong := range map[string]bool{"": false, "short": false, "longer": true, "caf\u00e9": false, "caf\u00e9s": true} {
		if got := limits.TooLong([]string{"ok", value}); got != tooLong {
			t.Errorf("TooLong(%q) with a limit of 5 bytes = %v, want %v", value, got, tooLong)
		}
	}
	// Unset limits are the defaults, as the codec reads them.
	if (formstate.Limits{}).TooLong([]string{string(make([]byte, 64<<10))}) || !(formstate.Limits{}).TooLong([]string{string(make([]byte, 64<<10+1))}) {
		t.Error("an unset limit is not 64 KB")
	}
}
