package fields

import (
	"testing"

	"github.com/goiridium/iridium/core/logger"
)

// Options(nil) - for example an app passing on a lookup that returned no map -
// left DefaultValue with no options. The assert only logs when internal asserts
// are off (the production setting), and the code then read the nil map anyway:
// a nil-pointer panic in production.
func TestSelectConcreteDefaultValueWithoutOptionsDoesNotPanicWhenAssertsAreOff(t *testing.T) {
	previous := logger.Asserts()
	logger.SetAsserts(false)
	t.Cleanup(func() { logger.SetAsserts(previous) })

	sc := NewSelectConcrete("Owner").Options(nil).DefaultValue("alice")
	if len(sc.AlpineLabelsArr) != 1 || sc.AlpineLabelsArr[0] != "alice" {
		t.Fatalf("labels = %v, want the value itself", sc.AlpineLabelsArr)
	}
}
