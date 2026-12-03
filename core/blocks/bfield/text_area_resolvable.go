package bfield

import (
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/tools"
)

type TextAreaBlockResolvable[Ctx ctxbase.CustomContext] struct {
	PlaceholderStr tools.Resolvable[Ctx, string]
	ResizableBool  tools.Resolvable[Ctx, bool]
	MaxLengthInt   tools.Resolvable[Ctx, int]
	MinLengthInt   tools.Resolvable[Ctx, int]
	SpellCheckBool tools.Resolvable[Ctx, bool]
	RowsInt        tools.Resolvable[Ctx, int]
}

func NewTextAreaBlockResolvable[Ctx ctxbase.CustomContext]() *TextAreaBlockResolvable[Ctx] {
	return &TextAreaBlockResolvable[Ctx]{
		MaxLengthInt: tools.Resolvable[Ctx, int]{IsStatic: true, StaticValue: -1},
		MinLengthInt: tools.Resolvable[Ctx, int]{IsStatic: true, StaticValue: -1},
		RowsInt:      tools.Resolvable[Ctx, int]{IsStatic: true, StaticValue: -1},
	}
}

func (i *TextAreaBlockResolvable[Ctx]) Clone() *TextAreaBlockResolvable[Ctx] {
	return &TextAreaBlockResolvable[Ctx]{
		PlaceholderStr: i.PlaceholderStr,
		ResizableBool:  i.ResizableBool,
		MaxLengthInt:   i.MaxLengthInt,
		MinLengthInt:   i.MinLengthInt,
		SpellCheckBool: i.SpellCheckBool,
		RowsInt:        i.RowsInt,
	}
}
