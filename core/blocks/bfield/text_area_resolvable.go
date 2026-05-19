package bfield

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
)

type TextAreaBlockResolvable[Ctx context.CustomContext] struct {
	PlaceholderStr tools.Resolvable[Ctx, string]
	ResizeableBool tools.Resolvable[Ctx, bool]
	MaxLengthInt   tools.Resolvable[Ctx, int]
	MinLengthInt   tools.Resolvable[Ctx, int]
	SpellCheckBool tools.Resolvable[Ctx, bool]
	RowsInt        tools.Resolvable[Ctx, int]
}

func NewTextAreaBlockResolvable[Ctx context.CustomContext]() *TextAreaBlockResolvable[Ctx] {
	return &TextAreaBlockResolvable[Ctx]{
		MaxLengthInt: tools.Resolvable[Ctx, int]{IsStatic: true, StaticValue: -1},
		MinLengthInt: tools.Resolvable[Ctx, int]{IsStatic: true, StaticValue: -1},
		RowsInt:      tools.Resolvable[Ctx, int]{IsStatic: true, StaticValue: -1},
	}
}

func (i *TextAreaBlockResolvable[Ctx]) Clone() *TextAreaBlockResolvable[Ctx] {
	return &TextAreaBlockResolvable[Ctx]{
		PlaceholderStr: i.PlaceholderStr,
		ResizeableBool: i.ResizeableBool,
		MaxLengthInt:   i.MaxLengthInt,
		MinLengthInt:   i.MinLengthInt,
		SpellCheckBool: i.SpellCheckBool,
		RowsInt:        i.RowsInt,
	}
}
