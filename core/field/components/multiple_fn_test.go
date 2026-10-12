package components

import (
	"slices"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type multipleFnModel struct{ Tags []string }

// A select or radio group made multiple per request (MultipleFn) kept the
// field's single-value type, so a typed AfterStateUpdated saw only the first
// selection and returned it alone: the other selections were lost when the
// field rendered again. MultipleFn gives the field a []string value, as
// Multiple does.
func TestMultipleFnHooksSeeEverySelection(t *testing.T) {
	multiple := func(*ctxForm.Field[multipleFnModel]) bool { return true }
	keep := func(seen *[]string) func([]string, *ctxForm.Field[multipleFnModel]) ([]string, error) {
		return func(tags []string, _ *ctxForm.Field[multipleFnModel]) ([]string, error) {
			*seen = tags
			return tags, nil
		}
	}

	var seenSelect, seenRadio []string
	hooks := map[string]func([]string, *ctxForm.Field[multipleFnModel]) ([]string, error){
		"select": NewSelectResolvable[multipleFnModel, string]("Tags").
			MultipleFn(multiple).AfterStateUpdated(keep(&seenSelect)).GetAfterStateUpdated(),
		"radio": NewRadioResolvable[multipleFnModel, string]("Tags").
			MultipleFn(multiple).AfterStateUpdated(keep(&seenRadio)).GetAfterStateUpdated(),
	}
	for name, hook := range hooks {
		got, err := hook([]string{"a", "b"}, &ctxForm.Field[multipleFnModel]{})
		if err != nil || !slices.Equal(got, []string{"a", "b"}) {
			t.Errorf("%s: the hook kept %v (error %v), want both selections", name, got, err)
		}
	}
	if !slices.Equal(seenSelect, []string{"a", "b"}) || !slices.Equal(seenRadio, []string{"a", "b"}) {
		t.Fatalf("the hooks saw %v and %v, want both selections", seenSelect, seenRadio)
	}
}
