package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type InputConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.TextInputBlock
}

func NewInputConcrete(name string) *InputConcrete {
	return &InputConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		TextInputBlock:        bfield.NewTextInputBlock(),
	}
}

//func (i *InputConcrete) Text(t string) *InputConcrete {
//	i.TextStr = t
//	return i
//}

func (i *InputConcrete) GetName() string {
	return i.DataPathStr
}

func (i *InputConcrete) Description(description string) *InputConcrete {
	i.DescriptionStr = description
	return i
}

// Override
func (i *InputConcrete) ColumnSpan(spans any) *InputConcrete {
	i.BaseFieldConcrete.ColumnSpan(spans)
	return i
}

func (i *InputConcrete) SetInline(inline bool) *InputConcrete {
	i.InlineBool = inline
	return i
}

func (i *InputConcrete) IsInline() bool {
	return i.InlineBool
}

// Setters

func (i *InputConcrete) SetSuffixIcon(icon *icon.Icon) *InputConcrete {
	i.PostfixIconObj = icon
	return i
}

func (i *InputConcrete) SetPrefixIcon(icon *icon.Icon) *InputConcrete {
	i.PrefixIconObj = icon
	return i
}

func (i *InputConcrete) SetAttributes(attributes map[string]any) *InputConcrete {
	i.BaseFieldConcrete.AttributesMap = attributes
	return i
}

func (i *InputConcrete) SetLabel(label string) *InputConcrete {
	i.LabelStr = label
	return i
}

func (i *InputConcrete) SetPlaceholder(placeholder string) *InputConcrete {
	i.PlaceholderStr = placeholder
	return i
}

// Clearable renders a clear (X) control at the input's far right that empties
// the input via Alpine when clicked.
func (i *InputConcrete) Clearable() *InputConcrete {
	i.ClearableBool = true
	return i
}

func (i *InputConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	// TODO - ensure Numeric type allows for decimal values
	switch i.TypeStr {
	case config.NumberInputType.String():
		outRules = append(outRules, rules.Numeric())
		outRules = append(outRules, rules.NumberBetween(i.MinValueFlt, i.MaxValueFlt))
		if i.NumericStepFlt > 0 {
			outRules = append(outRules, rules.Step(i.NumericStepFlt))

			precision := rules.GetDecimalPlaces(i.NumericStepFlt)
			outRules = append(outRules, rules.Decimals(precision))
		}
	default:
		outRules = append(outRules, rules.LengthBetween(i.MinLengthInt, i.MaxLengthInt))
	}

	return outRules
}

func (i *InputConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormInput, i)
}
