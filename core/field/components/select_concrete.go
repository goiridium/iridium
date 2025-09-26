package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type SelectConcrete struct {
	field.BaseFormFieldConcrete
	OptionsArr map[string]string
}

func (i *SelectConcrete) GetDebounceRate() string {
	return i.BaseFormFieldConcrete.CDebounce
}

func (i *SelectConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Select, i)
}
