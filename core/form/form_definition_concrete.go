package form

import (
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
)

type FormDefinitonConcrete[T any] struct {
	*traits2.Actionable
	FieldsArr      []field.IFormFieldResolvable[T]
	FieldsMap      map[string]field.IFormFieldResolvable[T]
	GridColumnsMap map[string]int
	FormHooksArr   *FormLifecycleHooks[T]
	ModelDriver    driver.IDriver[T]
	DisabledBool   bool
}

func (fd *FormDefinitonConcrete[T]) GetFields() []field.IFormFieldResolvable[T] {
	return fd.FieldsArr
}
