package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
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
