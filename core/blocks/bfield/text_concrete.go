package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/bfield/constants"
)

type ITextInputBlock interface {
	IFieldBlock
	GetType() string
	GetMode() string
	GetNumericStep() float64
	IsAutocomplete() bool
	IsVisualPassword() bool
	GetPlaceholder() string
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	BlockComponent(block ITextInputBlock) templ.Component
	GetMaxValueFlt() float64
	GetMinValueFlt() float64
	HasMaxValue() bool
	HasMinValue() bool
	GetMaxLengthInt() int
	GetMinLengthInt() int
	GetPlaceholderStr() string
	GetPattern() string
	IsClearable() bool
}

type TextInputBlock struct {
	TypeStr            string
	ModeStr            string
	NumericStepFlt     float64
	AutocompleteBool   bool
	VisualPasswordBool bool
	PlaceholderStr     string
	PrefixIconObj      *icon.Icon
	PostfixIconObj     *icon.Icon
	MaxValueFlt        float64
	MinValueFlt        float64
	MaxValueSetBool    bool
	MinValueSetBool    bool
	MaxLengthInt       int
	MinLengthInt       int
	PatternStr         string
	// ClearableBool renders a clear (X) control at the input's far right that
	// empties the input via Alpine when the user clicks it.
	ClearableBool bool
}

func NewTextInputBlock() *TextInputBlock {
	return &TextInputBlock{
		TypeStr:        constants.TextType,
		ModeStr:        "",
		NumericStepFlt: constants.TextNumericStep,
		MinValueFlt:    constants.TextMinValue,
		MaxValueFlt:    constants.TextMaxValue,
		MinLengthInt:   constants.TextMinLength,
		MaxLengthInt:   constants.TextMaxLength,
	}
}

func (tib *TextInputBlock) GetType() string {
	return tib.TypeStr
}

func (tib *TextInputBlock) GetMode() string {
	return tib.ModeStr
}

func (tib *TextInputBlock) GetNumericStep() float64 {
	return tib.NumericStepFlt
}

func (tib *TextInputBlock) IsAutocomplete() bool {
	return tib.AutocompleteBool
}

func (tib *TextInputBlock) IsVisualPassword() bool {
	return tib.VisualPasswordBool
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

func (tib *TextInputBlock) GetMaxValueFlt() float64 {
	return tib.MaxValueFlt
}
func (tib *TextInputBlock) GetMinValueFlt() float64 {
	return tib.MinValueFlt
}

func (tib *TextInputBlock) HasMaxValue() bool {
	return tib.MaxValueSetBool
}

func (tib *TextInputBlock) HasMinValue() bool {
	return tib.MinValueSetBool
}
func (tib *TextInputBlock) GetMaxLengthInt() int {
	return tib.MaxLengthInt
}
func (tib *TextInputBlock) GetMinLengthInt() int {
	return tib.MinLengthInt
}
func (tib *TextInputBlock) GetPlaceholderStr() string {
	return tib.PlaceholderStr
}

func (tib *TextInputBlock) GetPattern() string {
	return tib.PatternStr
}

// IsClearable reports whether the input renders a clear (X) control.
func (tib *TextInputBlock) IsClearable() bool {
	return tib.ClearableBool
}
