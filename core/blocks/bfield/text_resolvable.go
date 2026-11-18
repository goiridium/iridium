package bfield

import (
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/tools"
	"github.com/iridiumgo/iridium-icons/icon"
)

type InputBlockResolvable[Ctx ctxBase.CustomContext] struct {
	TypeStr            tools.Resolvable[Ctx, string]
	ModeStr            tools.Resolvable[Ctx, string]
	NumericStepFlt     tools.Resolvable[Ctx, float64]
	AutocompleteBool   tools.Resolvable[Ctx, bool]
	VisualPasswordBool tools.Resolvable[Ctx, bool]
	ClearableBool      tools.Resolvable[Ctx, bool]
	TextStr            tools.Resolvable[Ctx, string]
	PostfixIconObj     tools.Resolvable[Ctx, *icon.Icon]
	PrefixIconObj      tools.Resolvable[Ctx, *icon.Icon]
	MaxValueFlt        tools.Resolvable[Ctx, float64]
	MinValueFlt        tools.Resolvable[Ctx, float64]
	MaxValueSetBool    bool
	MinValueSetBool    bool
	MinLengthInt       tools.Resolvable[Ctx, int]
	MaxLengthInt       tools.Resolvable[Ctx, int]
	PlaceholderStr     tools.Resolvable[Ctx, string]
	PatternStr         tools.Resolvable[Ctx, string]
}

func NewInputBlockResolvable[Ctx ctxBase.CustomContext]() *InputBlockResolvable[Ctx] {
	return &InputBlockResolvable[Ctx]{
		NumericStepFlt: tools.Resolvable[Ctx, float64]{StaticValue: constants.TextNumericStep, IsStatic: true},
		TypeStr:        tools.Resolvable[Ctx, string]{StaticValue: constants.TextType, IsStatic: true},
		ModeStr:        tools.Resolvable[Ctx, string]{StaticValue: "", IsStatic: true},
		MaxLengthInt:   tools.Resolvable[Ctx, int]{StaticValue: constants.TextMaxLength, IsStatic: true},
		MinLengthInt:   tools.Resolvable[Ctx, int]{StaticValue: constants.TextMinLength, IsStatic: true},
		MaxValueFlt:    tools.Resolvable[Ctx, float64]{StaticValue: constants.TextMaxValue, IsStatic: true},
		MinValueFlt:    tools.Resolvable[Ctx, float64]{StaticValue: constants.TextMinValue, IsStatic: true},
	}
}
func (s *InputBlockResolvable[Ctx]) Clone() *InputBlockResolvable[Ctx] {
	return &InputBlockResolvable[Ctx]{
		TextStr:            s.TextStr,
		PostfixIconObj:     s.PostfixIconObj,
		PrefixIconObj:      s.PrefixIconObj,
		TypeStr:            s.TypeStr,
		ModeStr:            s.ModeStr,
		NumericStepFlt:     s.NumericStepFlt,
		AutocompleteBool:   s.AutocompleteBool,
		VisualPasswordBool: s.VisualPasswordBool,
		ClearableBool:      s.ClearableBool,
		MaxValueFlt:        s.MaxValueFlt,
		MinValueFlt:        s.MinValueFlt,
		MaxValueSetBool:    s.MaxValueSetBool,
		MinValueSetBool:    s.MinValueSetBool,
		MaxLengthInt:       s.MaxLengthInt,
		MinLengthInt:       s.MinLengthInt,
		PlaceholderStr:     s.PlaceholderStr,
		PatternStr:         s.PatternStr,
	}
}
