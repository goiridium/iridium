package components

import (
	"testing"

	"github.com/iridiumgo/iridium/config"
)

// Options(nil) - for example an app passing on a lookup that returned no map -
// left DefaultValue with no options. The assert only logs when internal asserts
// are off (the production setting), and the code then read the nil map anyway:
// a nil-pointer panic in production.
func TestSelectConcreteDefaultValueWithoutOptionsDoesNotPanicWhenAssertsAreOff(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = false
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })

	sc := NewSelectConcrete("Owner").Options(nil).DefaultValue("alice")
	if len(sc.AlpineLabelsArr) != 1 || sc.AlpineLabelsArr[0] != "alice" {
		t.Fatalf("labels = %v, want the value itself", sc.AlpineLabelsArr)
	}
}
