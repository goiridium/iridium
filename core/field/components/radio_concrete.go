package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type RadioConcrete struct {
	field.BaseFormFieldConcrete
	Options          collections.OrderedMap[string, string]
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
	cr.Options = options
	return cr
}

func (cr *RadioConcrete) SetOptionAttributes(attributes map[string]templ.Attributes) *RadioConcrete {
	cr.OptionAttributes = attributes
	return cr
}

func (cr *RadioConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[RadioConcrete](views.Radio, cr))
}
