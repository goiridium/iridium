package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type DateTimeConcrete struct {
	field.BaseFormFieldConcrete
}

func NewDateTimeConcrete() *DateTimeConcrete {
	return &DateTimeConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: "date-time",
			},
		},
	}
}

// Setters
func (cr *DateTimeConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[DateTimeConcrete](views.DateTimePicker, cr))
}
