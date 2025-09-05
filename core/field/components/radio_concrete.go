package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ConcreteRadio struct {
	field.BaseConcreteFormField
	Options          collections.OrderedMap[string, string]
	OptionAttributes map[string]templ.Attributes
}

func (cr *ConcreteRadio) GetDebounceRate() string {
	// TODO implement me
	panic("implement me")
}

func NewConcreteRadio(name string) *ConcreteRadio {
	return &ConcreteRadio{
		BaseConcreteFormField: field.BaseConcreteFormField{
			BaseConcreteField: field.BaseConcreteField{
				NameStr: name,
			},
		},
	}
}

// Setters
func (cr *ConcreteRadio) SetOptions(options collections.OrderedMap[string, string]) *ConcreteRadio {
	cr.Options = options
	return cr
}

func (cr *ConcreteRadio) SetOptionAttributes(attributes map[string]templ.Attributes) *ConcreteRadio {
	cr.OptionAttributes = attributes
	return cr
}

func (cr *ConcreteRadio) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteRadio](views.Radio, cr))
}
