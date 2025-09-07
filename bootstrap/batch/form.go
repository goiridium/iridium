package batch

import (
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/bootstrap/typed"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/field/components"
)

func RegisterFormResolvers[T any]() {
	components.RegisterInput[models.User]()
	components.RegisterButtonResolvers[T]()
	field.RegisterBaseFormFieldLayoutResolvers[T]()
	field.RegisterBaseFormField[T]()
	field.RegisterBaseFieldResolver[T]()
	typed.RegisterTableResolvers[T]()
	typed.RegisterFormResolvers[T]()
	typed.RegisterFormPageResolver[T]()
	typed.RegisterTablePageResolver[T]()
}
