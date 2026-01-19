package components

import (
	"github.com/a-h/templ"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type RangeConcrete struct {
	*field.BaseFormFieldConcrete
	*field2.RangeBlock
}

func NewRangeConcrete(name string) *RangeConcrete {
	return &RangeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		RangeBlock:            field2.NewRangeBlock(),
	}
}

func (i *RangeConcrete) GetName() string {
	return i.FormPathNameStr
}

func (i *RangeConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	return i.BaseFormFieldConcrete.GenerateImplicitRules()
}

func (r *RangeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormRange, r)
}
