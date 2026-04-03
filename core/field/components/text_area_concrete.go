package components

import (
	"github.com/a-h/templ"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/rules"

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

func (i *TextAreaConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	if i.MinLengthInt != -1 {
		outRules = append(outRules, rules.MinLength(i.MinLengthInt))
	}
	if i.MaxLengthInt != -1 {
		outRules = append(outRules, rules.MinLength(i.MinLengthInt))
	}
	outRules = append(outRules, rules.Single())
	return outRules
}

func (cr *TextAreaConcrete) Component() templ.Component {
	if cr.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormTextArea, cr)
}
