package bootstrap

import (
	"strings"
	"testing"
)

type hintPayload[T any] struct{ value T }

type plainHintPayload struct{}

// A missing view for a generic payload, such as a table of a model whose
// table views nothing registered, names the registration that provides it.
// Other missing views keep the plain message.
func TestMissingGenericViewNamesTheRegistration(t *testing.T) {
	_, err := ResolveTypedView("hint::view", &hintPayload[int]{})
	if err == nil || !strings.Contains(err.Error(), "batch.RegisterTableViews[Model]()") {
		t.Fatalf("generic payload: err = %v, want the registration named", err)
	}
	_, err = ResolveTypedView("hint::view", &plainHintPayload{})
	if err == nil || strings.Contains(err.Error(), "RegisterTableViews") {
		t.Fatalf("plain payload: err = %v, want the plain message", err)
	}
}
