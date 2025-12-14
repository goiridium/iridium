package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type ITextAreaBlock interface {
	IFieldBlock
	GetPlaceholder() string
	IsResizeable() bool
	MaxLength() uint
	MinLength() uint
	BlockComponent(block ITextAreaBlock) templ.Component
}

type TextAreaBlock struct {
	PlaceholderStr string
	ResizeableBool bool
	MaxLengthInt   uint
	MinLengthInt   uint
}

func NewTextAreaBlock() *TextAreaBlock {
	return &TextAreaBlock{
		MaxLengthInt: 10000,
	}
}

func (tib *TextAreaBlock) GetPlaceholder() string {
	return tib.PlaceholderStr
}

func (tib *TextAreaBlock) IsResizeable() bool {
	return tib.ResizeableBool
}

func (tib *TextAreaBlock) MaxLength() uint {
	return tib.MaxLengthInt
}

func (tib *TextAreaBlock) MinLength() uint {
	return tib.MinLengthInt
}

func (tib *TextAreaBlock) BlockComponent(block ITextAreaBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.TextAreaBlock, block)
}
