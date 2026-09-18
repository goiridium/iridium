package formstate_test

import (
	"errors"
	"testing"

	"github.com/iridiumgo/iridium/core/formstate"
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
		{name: "value", values: map[string][]string{"name": {"long"}}, limits: func() formstate.Limits { limits := formstate.DefaultLimits(); limits.MaxStringBytes = 3; return limits }()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := formstate.ValidateSubmittedValues(test.values, test.limits); !errors.Is(err, formstate.ErrTooLarge) {
				t.Fatalf("expected bounded submission failure, got %v", err)
			}
		})
	}
}
