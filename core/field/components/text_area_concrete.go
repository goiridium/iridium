package components

import (
	"github.com/a-h/templ"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type TextAreaConcrete struct {
	*field.BaseFormFieldConcrete
	*field2.TextAreaBlock
}

func (i *TextAreaConcrete) GetName() string {
	return i.FormPathNameStr
}

func NewTextAreaConcrete(name string) *TextAreaConcrete {
	return &TextAreaConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		TextAreaBlock:         field2.NewTextAreaBlock(),
	}
}

func (cr *TextAreaConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormTextArea, cr)
}
