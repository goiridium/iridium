package batch

import (
	"github.com/asosick/iridium/bootstrap/typed"
)

func RegisterFormResolvers[T any]() {
	typed.RegisterTableResolvers[T]()
	typed.RegisterFormResolvers[T]()
	typed.RegisterFormPageResolver[T]()
	typed.RegisterTablePageResolver[T]()
}
