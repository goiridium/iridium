package repeater

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type RepeaterConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	ReorderableBool   bool
	DeleteableBool    bool
	DuplicateableBool bool
	CollapsableBool   bool
	ResolvedJson      string
	AddRequestRoute   string
}

func NewRepeaterConcrete(name string) *RepeaterConcrete {
	return &RepeaterConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
	}
}

func (g *RepeaterConcrete) GetFields() []field.IFormField {
	return g.Fields
}

func (g *RepeaterConcrete) GetSchema() []field.IFormField {
	return g.Fields
}

func (r *RepeaterConcrete) Component() templ.Component {
	return bootstrap.MustResolveViewFromConcrete(views.Repeater, r)
}
