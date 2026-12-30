package bfield

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type ITextAreaBlock interface {
	IFieldBlock
	GetPlaceholder() string
	IsResizable() bool
	GetMaxLength() int
	GetMinLength() int
	IsSpellChecked() bool
	IsSpellCheckSet() bool
	GetRows() int
	BlockComponent(block ITextAreaBlock) templ.Component
}

type TextAreaBlock struct {
	PlaceholderStr string
	ResizableBool  bool
	MaxLengthInt   int
	MinLengthInt   int
	SpellCheckBool bool
	// SpellCheckSetBool marks SpellCheckBool as set: the textarea then says
	// spellcheck="true" or "false". Unset, the browser decides.
	SpellCheckSetBool bool
	RowsInt           int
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

func (tib *TextAreaBlock) IsResizable() bool {
	return tib.ResizableBool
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

// IsSpellCheckSet reports whether spell checking was turned on or off.
func (tib *TextAreaBlock) IsSpellCheckSet() bool {
	return tib.SpellCheckSetBool
}

func (tib *TextAreaBlock) GetRows() int {
	return tib.RowsInt
}

func (tib *TextAreaBlock) BlockComponent(block ITextAreaBlock) templ.Component {
	return registry.MustResolveTypedView(viewname.TextAreaBlock, block)
}
