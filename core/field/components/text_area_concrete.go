package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type TextAreaConcrete struct {
	field.BaseFormFieldConcrete
	PlaceholderStr string
	ResizeableBool bool
	MaxLengthInt   int
	MinLengthInt   int
	SpellCheckBool bool
}

func (cr *TextAreaConcrete) GetDebounceRate() string {
	return cr.CDebounce
}

func NewTextAreaConcrete(name string) *TextAreaConcrete {
	return &TextAreaConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: name,
			},
		},
	}
}

func (cr *TextAreaConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TextArea, cr)
}
