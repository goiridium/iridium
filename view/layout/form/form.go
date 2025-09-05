package form

import (
	"github.com/asosick/iridium/core/form"
)

type Form struct {
	form.FormInstance
}

func NewForm(form form.FormInstance) Form {
	return Form{
		FormInstance: form,
	}
}
