package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type TextAreaConcrete struct {
	field.BaseFormFieldConcrete
}

func NewTextAreaConcrete() *TextAreaConcrete {
	return &TextAreaConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: "date-time",
			},
		},
	}
}

// Setters
func (cr *TextAreaConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[TextAreaConcrete](views.TextArea, cr))
}
