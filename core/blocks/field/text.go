package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/view/icon"
)

type ITextInputBlock interface {
	GetId() string
	GetName() string
	GetValue() []string
	GetSingleValue() string
	IsRequired() bool
	IsReadOnly() bool
	GetType() string
	GetMode() string
	GetNumericStep() int
	IsAutoComplete() bool
	IsDisabled() bool
	GetLabel() string
	GetPlaceholder() string
	IsInline() bool
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	GetAttributes() templ.Attributes
	BlockComponent(block ITextInputBlock) templ.Component
	GetValidationMessage() string
}

type TextInputBlock struct {
	TypeStr          string
	ModeStr          string
	DescriptionStr   string
	NumericStepInt   int
	AutoCompleteBool bool
	DisabledBool     bool
	InlineBool       bool
	LabelStr         string
	PlaceholderStr   string
	PrefixIconObj    *icon.Icon
	PostfixIconObj   *icon.Icon
	AttributesMap    map[string]any
}

func NewTextInputBlock(name string) *TextInputBlock {
	return &TextInputBlock{
		TypeStr:          "text",
		ModeStr:          "default",
		DescriptionStr:   "",
		NumericStepInt:   1,
		AutoCompleteBool: false,
		DisabledBool:     false,
		InlineBool:       false,
		LabelStr:         name,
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

func (tib *TextInputBlock) IsDisabled() bool {
	return tib.DisabledBool
}

func (tib *TextInputBlock) GetLabel() string {
	return tib.LabelStr
}

func (tib *TextInputBlock) GetPlaceholder() string {
	return tib.PlaceholderStr
}

func (tib *TextInputBlock) IsInline() bool {
	return tib.InlineBool
}

func (tib *TextInputBlock) GetPrefixIcon() *icon.Icon {
	return tib.PrefixIconObj
}

func (tib *TextInputBlock) GetPostfixIcon() *icon.Icon {
	return tib.PostfixIconObj
}

func (tib *TextInputBlock) GetAttributes() templ.Attributes {
	return tib.AttributesMap
}

func (tib *TextInputBlock) BlockComponent(block ITextInputBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.InputBlock, block)
}
