package wizard

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var wizardResolverTypes registry.Registrations

func registerWizardResolverOnce[T any](register func()) {
	wizardResolverTypes.Do(reflect.TypeFor[T](), register)
}
