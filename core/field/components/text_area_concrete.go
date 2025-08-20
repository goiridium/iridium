package components

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/field"
)

type ConcreteTextArea struct {
	field.BaseConcreteFormField
}

func NewConcreteTextArea() *ConcreteTextArea {
	return &ConcreteTextArea{
		BaseConcreteFormField: field.BaseConcreteFormField{
			BaseConcreteField: field.BaseConcreteField{
				Name: "date-time",
			},
		},
	}
}

// Setters
func (cr *ConcreteTextArea) Component() templ.Component {
	return unwrapComponent(bootstrap.ResolveTypedView[ConcreteTextArea](bootstrap.TextArea, cr))
}
