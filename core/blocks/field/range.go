package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type IRangeBlock interface {
	IFieldBlock
	GetMin() float32
	GetMax() float32
	GetStepFloat() float32
	BlockComponent(block IRangeBlock) templ.Component
}

type RangeBlock struct {
	Min       float32
	Max       float32
	StepFloat float32
}

func NewRangeBlock() *RangeBlock {
	return &RangeBlock{
		Min:       0,
		Max:       100,
		StepFloat: 1,
	}
}

func (rb *RangeBlock) GetMin() float32 {
	return rb.Min
}

func (rb *RangeBlock) GetMax() float32 {
	return rb.Max
}

func (rb *RangeBlock) GetStepFloat() float32 {
	return rb.StepFloat
}

func (rb *RangeBlock) BlockComponent(block IRangeBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.RangeBlock, block)
}
