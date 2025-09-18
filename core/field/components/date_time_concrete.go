package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
)

type DateTimeConcrete struct {
	field.BaseFormFieldConcrete
}

func (cr *DateTimeConcrete) GetDebounceRate() string {
	return cr.CDebounce
}

func NewDateTimeConcrete(name string) *DateTimeConcrete {
	return &DateTimeConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: name,
			},
		},
	}
}

// Setters
func (cr *DateTimeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.DateTimePicker, cr)
}
