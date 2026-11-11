package components_test

import (
	"reflect"
	"testing"

	"github.com/goiridium/iridium/core/field/components"
)

type colourRuleModel struct {
	ID     uint
	Colour string
}

// A colour field offered rule methods that can't tell colours apart: on a
// colour, always #rrggbb in lower case, Alpha, AlphaNumeric, AlphaDash, the
// IP and JSON rules and Uppercase always fail, Lowercase and Ascii always
// pass, and the length rules always see 7. They are gone; Regex and the
// starts and ends-with rules stay.
func TestAColourFieldOffersOnlyRulesThatCanTellColoursApart(t *testing.T) {
	colour := reflect.TypeFor[*components.ColorResolvable[colourRuleModel, string]]()
	for _, gone := range []string{"Alpha", "AlphaNumeric", "AlphaDash", "Ascii", "IPAddress", "IPAddressWithPort", "JSON", "Lowercase", "Uppercase", "ExactLength", "LengthBetween"} {
		for _, name := range []string{gone, gone + "Fn"} {
			if _, ok := colour.MethodByName(name); ok {
				t.Errorf("a colour field still offers %s", name)
			}
		}
	}
	for _, kept := range []string{"Required", "In", "Regex", "StartsWith", "EndsWith", "DoesntStartWith", "DoesntEndWith"} {
		if _, ok := colour.MethodByName(kept); !ok {
			t.Errorf("a colour field no longer offers %s", kept)
		}
	}
}
