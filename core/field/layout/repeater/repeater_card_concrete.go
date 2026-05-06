package repeater

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type RepeaterCardConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	ReorderableBool   bool
	DeleteableBool    bool
	DuplicateableBool bool
	CollapsableBool   bool
	Index             int
	RepeaterNameStr   string
}

func NewRepeaterCardConcrete(name string) *RepeaterCardConcrete {
	return &RepeaterCardConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
	}
}

func (rcc *RepeaterCardConcrete) Component() templ.Component {
	return bootstrap.MustResolveViewFromConcrete(views.RepeaterCard, rcc)
}
