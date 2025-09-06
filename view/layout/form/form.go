package form

import (
	"github.com/asosick/iridium/core/form"
)

type Form struct {
	form.FormConcrete
}

func NewForm(form form.FormConcrete) Form {
	return Form{
		FormConcrete: form,
	}
}
