package components

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/field"
)

type ConcreteDateTime struct {
	field.BaseConcreteFormField
}

func NewConcreteDateTime() *ConcreteDateTime {
	return &ConcreteDateTime{
		BaseConcreteFormField: field.BaseConcreteFormField{
			BaseConcreteField: field.BaseConcreteField{
				Name: "date-time",
			},
		},
	}
}

// Setters
func (cr *ConcreteDateTime) Component() templ.Component {
	return unwrapComponent(bootstrap.ResolveTypedView[ConcreteDateTime](bootstrap.DateTimePicker, cr))
}
