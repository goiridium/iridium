package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/view/icon"
)

type ITextInputBlock interface {
	IFieldBlock
	GetType() string
	GetMode() string
	GetNumericStep() int
	IsAutoComplete() bool
	GetPlaceholder() string
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	BlockComponent(block ITextInputBlock) templ.Component
}

type TextInputBlock struct {
	TypeStr          string
	ModeStr          string
	DescriptionStr   string
	NumericStepInt   int
	AutoCompleteBool bool
	PlaceholderStr   string
	PrefixIconObj    *icon.Icon
	PostfixIconObj   *icon.Icon
}

func NewTextInputBlock() *TextInputBlock {
	return &TextInputBlock{
		TypeStr:          "text",
		ModeStr:          "default",
		DescriptionStr:   "",
		NumericStepInt:   1,
		AutoCompleteBool: false,
	}
}

func (tib *TextInputBlock) GetType() string {
	return tib.TypeStr
}

func (tib *TextInputBlock) GetMode() string {
	return tib.ModeStr
}

func (tib *TextInputBlock) GetNumericStep() int {
	return tib.NumericStepInt
}

func (tib *TextInputBlock) IsAutoComplete() bool {
	return tib.AutoCompleteBool
}

func (tib *TextInputBlock) GetPlaceholder() string {
	return tib.PlaceholderStr
}

func (tib *TextInputBlock) GetPrefixIcon() *icon.Icon {
	return tib.PrefixIconObj
}

func (tib *TextInputBlock) GetPostfixIcon() *icon.Icon {
	return tib.PostfixIconObj
}

func (tib *TextInputBlock) BlockComponent(block ITextInputBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.InputBlock, block)
}
