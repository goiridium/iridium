package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/field"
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
