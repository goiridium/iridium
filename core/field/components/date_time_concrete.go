package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ConcreteDateTime struct {
	field.BaseConcreteFormField
}

func NewConcreteDateTime() *ConcreteDateTime {
	return &ConcreteDateTime{
		BaseConcreteFormField: field.BaseConcreteFormField{
			BaseConcreteField: field.BaseConcreteField{
				NameStr: "date-time",
			},
		},
	}
}

// Setters
func (cr *ConcreteDateTime) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteDateTime](views.DateTimePicker, cr))
}
