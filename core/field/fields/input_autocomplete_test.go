package fields

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
)

func TestInputAutocompleteTakesTokensOrACallback(t *testing.T) {
	ctx := &ctxform.Field[inputResolvableModel]{}
	email := func() *InputResolvable[inputResolvableModel] { return NewInput[inputResolvableModel]("Email") }
	for name, test := range map[string]struct {
		input *InputResolvable[inputResolvableModel]
		want  string
	}{
		"not called":     {email(), "off"},
		"without tokens": {email().Autocomplete(), "on"},
		"with tokens":    {email().Autocomplete("shipping", "email"), "shipping email"},
		"turned off":     {email().Autocomplete("email").Autocomplete("off"), "off"},
		"a callback": {email().AutocompleteFn(func(*ctxform.Field[inputResolvableModel]) (string, error) {
			return "one-time-code", nil
		}), "one-time-code"},
		"a callback without one": {email().AutocompleteFn(func(*ctxform.Field[inputResolvableModel]) (string, error) {
			return "", nil
		}), "off"},
	} {
		block := NewInputConcrete("Email")
		block.AutocompleteStr = test.input.AutocompleteStr.Get(ctx)
		if got := block.GetAutocomplete(); got != test.want {
			t.Errorf("%s: autocomplete is %q, want %q", name, got, test.want)
		}
	}
}
