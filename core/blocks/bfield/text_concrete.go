package bfield

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type ITextInputBlock interface {
	IFieldBlock
	GetType() string
	GetMode() string
	GetNumericStep() float64
	GetAutocomplete() string
	IsVisualPassword() bool
	GetPlaceholder() string
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	BlockComponent(block ITextInputBlock) templ.Component
	GetMaxValue() float64
	GetMinValue() float64
	HasMaxValue() bool
	HasMinValue() bool
	GetMaxLength() int
	GetMinLength() int
	GetPattern() string
	IsClearable() bool
}

type TextInputBlock struct {
	TypeStr            string
	ModeStr            string
	NumericStepFlt     float64
	AutocompleteStr    string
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

// Autocomplete is the autocomplete attribute the builders' Autocomplete sets:
// its tokens, or "on" without any.
func Autocomplete(tokens ...string) string {
	if len(tokens) == 0 {
		return "on"
	}
	return strings.Join(tokens, " ")
}

// GetAutocomplete returns the input's autocomplete attribute, "off" unless
// one is set.
func (tib *TextInputBlock) GetAutocomplete() string {
	if tib.AutocompleteStr == "" {
		return "off"
	}
	return tib.AutocompleteStr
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
	return registry.MustResolveTypedView(viewname.InputBlock, block)
}

func (tib *TextInputBlock) GetMaxValue() float64 {
	return tib.MaxValueFlt
}
func (tib *TextInputBlock) GetMinValue() float64 {
	return tib.MinValueFlt
}

func (tib *TextInputBlock) HasMaxValue() bool {
	return tib.MaxValueSetBool
}

func (tib *TextInputBlock) HasMinValue() bool {
	return tib.MinValueSetBool
}
func (tib *TextInputBlock) GetMaxLength() int {
	return tib.MaxLengthInt
}
func (tib *TextInputBlock) GetMinLength() int {
	return tib.MinLengthInt
}

func (tib *TextInputBlock) GetPattern() string {
	return tib.PatternStr
}

// IsClearable reports whether the input renders a clear (X) control.
func (tib *TextInputBlock) IsClearable() bool {
	return tib.ClearableBool
}
