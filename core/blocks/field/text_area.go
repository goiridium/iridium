package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
)

type ITextAreaBlock interface {
	IFieldBlock
	GetPlaceholder() string
	IsResizeable() bool
	GetMaxLength() uint
	GetMinLength() uint
	IsSpellChecked() bool
	GetRows() uint
	BlockComponent(block ITextAreaBlock) templ.Component
}

type TextAreaBlock struct {
	PlaceholderStr string
	ResizeableBool bool
	MaxLengthInt   uint
	MinLengthInt   uint
	SpellCheckBool bool
	RowsInt        uint
}

func NewTextAreaBlock() *TextAreaBlock {
	return &TextAreaBlock{
		MaxLengthInt: constants.TextAreaMaxLength,
		MinLengthInt: constants.TextAreaMinLength,
	}
}

func (tib *TextAreaBlock) GetPlaceholder() string {
	return tib.PlaceholderStr
}

func (tib *TextAreaBlock) IsResizeable() bool {
	return tib.ResizeableBool
}

func (tib *TextAreaBlock) GetMaxLength() uint {
	return tib.MaxLengthInt
}

func (tib *TextAreaBlock) GetMinLength() uint {
	return tib.MinLengthInt
}

func (tib *TextAreaBlock) IsSpellChecked() bool {
	return tib.SpellCheckBool
}

func (tib *TextAreaBlock) GetRows() uint {
	return tib.RowsInt
}

func (tib *TextAreaBlock) BlockComponent(block ITextAreaBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.TextAreaBlock, block)
}
