package bfield

import (
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/tools"
)

type RangeBlockResolvable[Ctx ctxbase.CustomContext] struct {
	MaxVal  tools.Resolvable[Ctx, float64]
	MinVal  tools.Resolvable[Ctx, float64]
	StepVal tools.Resolvable[Ctx, float64]
}

func NewRangeBlockResolvable[Ctx ctxbase.CustomContext]() *RangeBlockResolvable[Ctx] {
	return &RangeBlockResolvable[Ctx]{
		MaxVal:  tools.Resolvable[Ctx, float64]{IsStatic: true, StaticValue: constants.RangeMax},
		MinVal:  tools.Resolvable[Ctx, float64]{IsStatic: true, StaticValue: constants.RangeMin},
		StepVal: tools.Resolvable[Ctx, float64]{IsStatic: true, StaticValue: constants.RangeNumericStep},
	}
}

func (r *RangeBlockResolvable[Ctx]) Clone() *RangeBlockResolvable[Ctx] {
	return &RangeBlockResolvable[Ctx]{
		MaxVal:  r.MaxVal,
		MinVal:  r.MinVal,
		StepVal: r.StepVal,
	}
}
