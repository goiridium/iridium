package components

import (
	stdcontext "context"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/rules"
)

type SelectConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.SelectBlock
	HasCustomKeyValidation bool
}

func NewSelectConcrete(name string, contexts ...stdcontext.Context) *SelectConcrete {
	return &SelectConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		SelectBlock:           bfield.NewSelectBlock(contexts...),
	}
}

func (i *SelectConcrete) GetName() string {
	return i.DataPathStr
}

// Setters

func (i *SelectConcrete) Options(options collections.IOrderedMap[string, string]) *SelectConcrete {
	i.OptionsMap = options
	return i
}

func (i *SelectConcrete) OptionsRandom(options map[string]string) *SelectConcrete {
	i.OptionsMap = collections.NewUnorderedMap(options)
	return i
}

// Getters

func (i *SelectConcrete) Attributes(attr map[string]any) *SelectConcrete {
	i.AttributesMap = attr
	return i
}

func (i *SelectConcrete) DefaultValue(value string) *SelectConcrete {
	i.AlpineKeysArr = []string{value}
	// try to get label
	if i.OptionsMap == nil {
		logger.Assert("The concrete select variant requires the options method call to precede the default value. You likely have them reversed!")
	}
	label, ok := i.OptionsMap.Get(value)
	if !ok {
		label = value
	}
	i.AlpineLabelsArr = []string{label}
	return i
}

// Other

func (i *SelectConcrete) GenerateImplicitRules() []rules.IRule {
	if !i.ImplicitRulesBool {
		return []rules.IRule{}
	}

	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	// If users use remote searching, they need to specify how to enforce the key selection themselves
	// That is often just checking the key (usually an ID) is present in the target table. I don't want to do this for them
	// right now since it'll probably just screw up and piss people off.
	if !i.HasCustomKeyValidation && !i.SearchesRemoteBool {
		outRules = append(outRules, rules.In(i.OptionsMap.Keys()))
	}
	if len(i.DisabledOptionKeysArr) > 0 {
		outRules = append(outRules, rules.NotIn(i.DisabledOptionKeysArr))
	}

	if i.MultipleBool {
		min := i.MinCountInt
		if i.NullableSingleBool {
			min = 0
		}
		max := i.OptionsMap.Len()
		if i.MaxCountInt > 0 {
			max = i.MaxCountInt
		}
		outRules = append(outRules, rules.ArrayCountBetween(min, max))
	} else {
		outRules = append(outRules, rules.Single())
	}

	return outRules
}

func (i *SelectConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormSelect, i)
}
