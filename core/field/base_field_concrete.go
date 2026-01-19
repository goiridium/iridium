package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/logger"
)

type BaseFieldConcrete struct {
	IDStr                string
	NameStr              string
	FormPathNameStr      string
	InlineBool           bool
	RequiredBool         bool
	ValueArr             []string
	LabelStr             string
	FailedValidationBool bool
	ValidationMessageStr string
	ColumnSpanMap        map[string]int
	DefaultValueArr      []string
	DisabledBool         bool
	ReadOnlyBool         bool
	AttributesMap        templ.Attributes
}

func NewBaseFieldConcrete(name string) *BaseFieldConcrete {
	return &BaseFieldConcrete{
		IDStr:           fieldUtil.SanitizeNameToId(name),
		NameStr:         name,
		ValueArr:        []string{},
		DefaultValueArr: []string{},
		ColumnSpanMap:   map[string]int{},
		AttributesMap:   templ.Attributes{},
	}
}

func (bf *BaseFieldConcrete) GetColumnSpan() map[string]int {
	if bf.ColumnSpanMap == nil {
		return map[string]int{
			"xs": 1,
		}
	}
	return bf.ColumnSpanMap
}

func (bf *BaseFieldConcrete) ColumnSpan(spans interface{}) *BaseFieldConcrete {
	switch v := spans.(type) {
	case int:
		// If an integer is passed, set it for all breakpoints
		bf.ColumnSpanMap = map[string]int{"xs": v}
	case map[string]int:
		// If a map is passed, use it as-is
		bf.ColumnSpanMap = v
	}
	return bf
}

func (bf *BaseFieldConcrete) GetDefaultValue() []string {
	return bf.DefaultValueArr
}
func (bf *BaseFieldConcrete) GetSingleDefaultValue() string {
	if len(bf.DefaultValueArr) > 0 {
		return bf.DefaultValueArr[0]
	}
	return ""
}

func (bf *BaseFieldConcrete) IsDisabled() bool {
	return bf.DisabledBool
}

func (bf *BaseFieldConcrete) GetLabel() string {
	return bf.LabelStr
}

func (bf *BaseFieldConcrete) GetId() string {
	return bf.IDStr
}

func (bf *BaseFieldConcrete) GetValue() []string {
	return bf.ValueArr
}

func (bf *BaseFieldConcrete) GetName() string {
	return bf.NameStr
}

func (bf *BaseFieldConcrete) GetFormName() string {
	return bf.FormPathNameStr
}

func (bf *BaseFieldConcrete) SetValue(value []string) {
	bf.ValueArr = value
}

func (bf *BaseFieldConcrete) GetAttributes() templ.Attributes {
	return bf.AttributesMap
}

func (bf *BaseFieldConcrete) GetValueArr() []string {
	return bf.ValueArr
}

func (bf *BaseFieldConcrete) SetName(name string) *BaseFieldConcrete {
	bf.NameStr = name
	return bf
}

func (bf *BaseFieldConcrete) SetDefaultValue(defaultValue []string) *BaseFieldConcrete {
	bf.DefaultValueArr = defaultValue
	return bf
}

func (bf *BaseFieldConcrete) SetDisabled(disabled bool) *BaseFieldConcrete {
	bf.DisabledBool = disabled
	return bf
}

func (bf *BaseFieldConcrete) SetColumnSpan(m map[string]int) {
	bf.ColumnSpanMap = m
}

func (bf *BaseFieldConcrete) HasFailedValidation() bool {
	return bf.FailedValidationBool
}

func (bf *BaseFieldConcrete) GetValidationMessage() string {
	return bf.ValidationMessageStr
}

func (bf *BaseFieldConcrete) GetSingleValue() string {
	if len(bf.ValueArr) > 0 {
		return bf.ValueArr[0]
	}
	return ""
}

func (bf *BaseFieldConcrete) IsRequired() bool {
	return bf.RequiredBool
}

func (bf *BaseFieldConcrete) IsReadOnly() bool {
	return bf.ReadOnlyBool
}

func (bf *BaseFieldConcrete) IsInline() bool {
	return bf.InlineBool
}

func (bf *BaseFieldConcrete) RunValidation(value string) {
	passed := true
	validationMessage := ""

	// Run registered rules (if any)
	for _, rule := range bf.ValidationRulesFn {
		ok, msg := rule.ValidationCallback(ctx, currentValue)
		if !ok {
			passed = false
			validationMessage = msg
			break
		}

		// check if field was mutated by the rule itself
		if rule.CurrentlyRequired {
			bcf.RequiredBool = true
		}
	}
	// Run any custom rules (if any)
	for _, custom := range bf.CustomValidationRulesFn {
		ok, msg := custom.ValidationCallback(ctx, currentValue)
		if !ok {
			passed = false
			validationMessage = msg
			break
		}
		// check if field was mutated by the rule itself
		if custom.CurrentlyRequired {
			bcf.RequiredBool = true
		}
	}

	bcf.ValidationMessageStr = validationMessage
	bcf.FailedValidationBool = !passed
	logger.Debug("Failed Validation result inside: ", bcf.FailedValidationBool)
}
