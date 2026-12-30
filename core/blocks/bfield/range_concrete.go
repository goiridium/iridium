package bfield

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type IRangeBlock interface {
	IFieldBlock
	GetMin() float64
	GetMax() float64
	GetStep() float64
	BlockComponent(block IRangeBlock) templ.Component
}

type RangeBlock struct {
	MinFloat  float64
	MaxFloat  float64
	StepFloat float64
}

func NewRangeBlock() *RangeBlock {
	return &RangeBlock{
		MinFloat:  constants.RangeMin,
		MaxFloat:  constants.RangeMax,
		StepFloat: constants.RangeNumericStep,
	}
}

func (rb *RangeBlock) GetMin() float64 {
	return rb.MinFloat
}

func (rb *RangeBlock) GetMax() float64 {
	return rb.MaxFloat
}

func (rb *RangeBlock) GetStep() float64 {
	return rb.StepFloat
}

func (rb *RangeBlock) BlockComponent(block IRangeBlock) templ.Component {
	return registry.MustResolveTypedView(viewname.RangeBlock, block)
}
