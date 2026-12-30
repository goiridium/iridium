package filters

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/words"
)

type FilterField struct {
	ID                 string
	NameStr            string
	ValueArr           []string
	DefaultValueArr    []string
	LabelStr           string
	TooltipStr         string
	DescriptionStr     string
	RequiredBool       bool
	ReadOnlyBool       bool
	DisabledBool       bool
	InlineBool         bool
	AttributesMap      map[string]any
	ValidationMessages []string
	HiddenBool         bool
}

func NewFilterField(name string) *FilterField {
	return &FilterField{
		ID:                 "filter-" + name,
		NameStr:            name,
		ValueArr:           []string{},
		ValidationMessages: []string{},
		LabelStr:           words.Label(name),
		AttributesMap:      make(map[string]any),
	}
}

func (ff *FilterField) GetLabel() string {
	return ff.LabelStr
}

func (ff *FilterField) IsInline() bool {
	return ff.InlineBool
}

func (ff *FilterField) GetID() string {
	return ff.ID
}

func (ff *FilterField) GetName() string {
	return ff.NameStr
}

func (ff *FilterField) GetDefaultValue() []string {
	return ff.DefaultValueArr
}

func (ff *FilterField) GetSingleDefaultValue() string {
	if len(ff.DefaultValueArr) == 0 {
		return ""
	}
	return ff.DefaultValueArr[0]
}

func (ff *FilterField) GetValue() []string {
	return ff.ValueArr
}

func (ff *FilterField) IsRequired() bool {
	return ff.RequiredBool
}

// ShouldHideRequired reports whether the required indicator should be hidden.
// Filter fields never render a required indicator, so this is always false; it
// exists to satisfy the shared field interface.
func (ff *FilterField) ShouldHideRequired() bool {
	return false
}

func (ff *FilterField) GetSingleValue() string {
	if len(ff.ValueArr) == 0 {
		return ""
	}
	return ff.ValueArr[0]
}

func (ff *FilterField) IsReadOnly() bool {
	return ff.ReadOnlyBool
}

func (ff *FilterField) IsDisabled() bool {
	return ff.DisabledBool
}

func (ff *FilterField) GetAttributes() templ.Attributes {
	return ff.AttributesMap
}

func (ff *FilterField) GetValidationMessages() []string {
	return ff.ValidationMessages
}

func (ff *FilterField) IsHidden() bool {
	return ff.HiddenBool
}

func (ff *FilterField) GetTooltip() string {
	return ff.TooltipStr
}

func (ff *FilterField) GetDescription() string {
	return ff.DescriptionStr
}
