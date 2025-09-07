package batch

import (
	"github.com/asosick/iridium/bootstrap/typed"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/form/tree"
)

func RegisterFormResolvers[T any]() {
	components.RegisterInput[T]()
	components.RegisterButtonResolvers[T]()
	field.RegisterBaseFormFieldLayoutResolvers[T]()
	field.RegisterBaseFormField[T]()
	field.RegisterBaseFieldResolver[T]()
	typed.RegisterTableResolvers[T]()
	form.RegisterFormResolver[T]()
	typed.RegisterFormPageResolver[T]()
	typed.RegisterTablePageResolver[T]()
	tree.RegisterRootResolver[T]()
}
