package repeater

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type RepeaterCardConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	ReorderableBool bool
	DeletableBool   bool
	DuplicableBool  bool
	CollapsibleBool bool
	Index           int
	RepeaterNameStr string
	ItemIDStr       string
}

func NewRepeaterCardConcrete(name string) *RepeaterCardConcrete {
	return &RepeaterCardConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
	}
}

func (rcc *RepeaterCardConcrete) Component() templ.Component {
	return registry.MustResolveViewFromConcrete(viewname.RepeaterCard, rcc)
}

func (rcc *RepeaterCardConcrete) SetRepeaterItemID(itemID string) {
	rcc.ItemIDStr = itemID
}

func (rcc *RepeaterCardConcrete) RepeaterItemID() string {
	return rcc.ItemIDStr
}
