package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type ITextAreaBlock interface {
	IFieldBlock
	GetPlaceholder() string
	IsResizeable() bool
	GetMaxLength() int
	GetMinLength() int
	IsSpellChecked() bool
	GetRows() int
	BlockComponent(block ITextAreaBlock) templ.Component
}

type TextAreaBlock struct {
	PlaceholderStr string
	ResizeableBool bool
	MaxLengthInt   int
	MinLengthInt   int
	SpellCheckBool bool
	RowsInt        int
}

func NewTextAreaBlock() *TextAreaBlock {
	return &TextAreaBlock{
		MaxLengthInt: -1,
		MinLengthInt: -1,
	}
}

func (tib *TextAreaBlock) GetPlaceholder() string {
	return tib.PlaceholderStr
}

func (tib *TextAreaBlock) IsResizeable() bool {
	return tib.ResizeableBool
}

func (tib *TextAreaBlock) GetMaxLength() int {
	return tib.MaxLengthInt
}

func (tib *TextAreaBlock) GetMinLength() int {
	return tib.MinLengthInt
}

func (tib *TextAreaBlock) IsSpellChecked() bool {
	return tib.SpellCheckBool
}

func (tib *TextAreaBlock) GetRows() int {
	return tib.RowsInt
}

func (tib *TextAreaBlock) BlockComponent(block ITextAreaBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.TextAreaBlock, block)
}
