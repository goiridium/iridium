package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
)

type RadioConcrete struct {
	field.BaseFormFieldConcrete
	OptionsArr       collections.OrderedMap[string, string]
	OptionAttributes map[string]templ.Attributes
}

func (cr *RadioConcrete) GetDebounceRate() string {
	// TODO implement me
	panic("implement me")
}

func NewRadioConcrete(name string) *RadioConcrete {
	return &RadioConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: name,
			},
		},
	}
}

// Setters
func (cr *RadioConcrete) SetOptions(options collections.OrderedMap[string, string]) *RadioConcrete {
	cr.OptionsArr = options
	return cr
}

func (cr *RadioConcrete) SetOptionAttributes(attributes map[string]templ.Attributes) *RadioConcrete {
	cr.OptionAttributes = attributes
	return cr
}

func (cr *RadioConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Radio, cr)
}
