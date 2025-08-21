package form

import (
	"github.com/asosick/iridium/core/form"
)

type ConcreteForm struct {
	form.FormInstance
}

func NewConcreteForm(form form.FormInstance) ConcreteForm {
	return ConcreteForm{
		FormInstance: form,
	}
}
