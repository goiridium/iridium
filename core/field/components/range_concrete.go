package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
)

type RangeConcrete struct {
	field.BaseFormFieldConcrete
	MaxFloat  float32
	MinFloat  float32
	StepFloat float32
}

func (r *RangeConcrete) GetDebounceRate() string {
	return r.CDebounce
}

func NewRangeConcrete(name string) *RangeConcrete {
	return &RangeConcrete{
		BaseFormFieldConcrete: *field.NewBaseFormFieldConcrete(name),
	}
}

func (r *RangeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Range, r)
}
