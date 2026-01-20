package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
)

type IRangeBlock interface {
	IFieldBlock
	GetMin() float32
	GetMax() float32
	GetStep() float32
	BlockComponent(block IRangeBlock) templ.Component
}

type RangeBlock struct {
	MinFloat  float32
	MaxFloat  float32
	StepFloat float32
}

func NewRangeBlock() *RangeBlock {
	return &RangeBlock{
		MinFloat:  constants.RangeMin,
		MaxFloat:  constants.RangeMax,
		StepFloat: constants.RangeNumericStep,
	}
}

func (rb *RangeBlock) GetMin() float32 {
	return rb.MinFloat
}

func (rb *RangeBlock) GetMax() float32 {
	return rb.MaxFloat
}

func (rb *RangeBlock) GetStep() float32 {
	return rb.StepFloat
}

func (rb *RangeBlock) BlockComponent(block IRangeBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.RangeBlock, block)
}
