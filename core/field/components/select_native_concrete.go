package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
)

type SelectNativeConcrete struct {
	*field.BaseFormFieldConcrete
	OptionsArr collections.IOrderedMap[string, string]
}

func NewSelectNativeConcrete(name string) *SelectNativeConcrete {
	return &SelectNativeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
	}
}

func (i *SelectNativeConcrete) Options(options collections.IOrderedMap[string, string]) *SelectNativeConcrete {
	i.OptionsArr = options
	return i
}

func (i *SelectNativeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormSelectNative, i)
}
