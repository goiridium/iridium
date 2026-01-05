package components

import (
	"github.com/a-h/templ"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type DateTimeConcrete struct {
	*field.BaseFormFieldConcrete
	*field2.DateTimeBlock
}

func (i *DateTimeConcrete) GetName() string {
	return i.FormPathNameStr
}

func NewDateTimeConcrete(name string) *DateTimeConcrete {
	return &DateTimeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		DateTimeBlock:         field2.NewDateTimeBlock(),
	}
}

func (cr *DateTimeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormDateTimePicker, cr)
}
