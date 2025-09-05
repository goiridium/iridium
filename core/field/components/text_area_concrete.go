package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ConcreteTextArea struct {
	field.BaseConcreteFormField
}

func NewConcreteTextArea() *ConcreteTextArea {
	return &ConcreteTextArea{
		BaseConcreteFormField: field.BaseConcreteFormField{
			BaseConcreteField: field.BaseConcreteField{
				NameStr: "date-time",
			},
		},
	}
}

// Setters
func (cr *ConcreteTextArea) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteTextArea](views.TextArea, cr))
}
