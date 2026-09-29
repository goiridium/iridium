package wizard

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var wizardResolverTypes bootstrap.Registrations

func registerWizardResolverOnce[T any](register func()) {
	wizardResolverTypes.Do(reflect.TypeFor[T](), register)
}
