package field

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/rules"
)

// BaseFieldConcrete is the resolved form-field handed to views.
// It is embedded inside of other more refined form fields like inputs, switches, etc.
type BaseFieldConcrete struct {
	IDStr string
	// IDPrefixStr is what IDStr starts with in a form that shares its page with
	// another ("edit-"), for the ids a layout makes from something else.
	IDPrefixStr string
	NameStr     string
	// DataPathStr gorilla-shaped, used as the HTML <input name=…>
	//     attribute and the value-lookup key during fill. Presentational
	//      layouts (tabs, fieldset, card, wizard, grid) DON'T contribute.
	DataPathStr string

	// TreePathStr tree-unique, used for live-update targets,
	// FieldsMap keys, and Set/Get navigation. Every layout contributes.
	TreePathStr          string
	InlineBool           bool
	RequiredBool         bool
	HideRequiredBool     bool
	HiddenBool           bool
	ValueArr             []string
	LabelStr             string
	TooltipStr           string
	DescriptionStr       string
	FailedValidationBool bool
	ValidationMessageArr []string
	ColumnSpanMap        map[string]int
	DefaultValueArr      []string
	DisabledBool         bool
	ReadOnlyBool         bool
	StateRetainedBool    bool
	DehydratedBool       bool
	ImplicitRulesBool    bool
	AttributesMap        templ.Attributes
}

// NewBaseFieldConcrete builds a field named name. Its data and tree paths start
// as the name, so a field built on its own (outside a form, whose resolution
// sets the full paths) posts under it.
func NewBaseFieldConcrete(name string) *BaseFieldConcrete {
	return &BaseFieldConcrete{
		IDStr:                fieldutil.SanitizeNameToID(name),
		NameStr:              name,
		DataPathStr:          name,
		TreePathStr:          name,
		ValueArr:             []string{},
		ValidationMessageArr: []string{},
		DefaultValueArr:      []string{},
		ColumnSpanMap:        map[string]int{},
		AttributesMap:        templ.Attributes{},
		StateRetainedBool:    true,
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

func (bf *BaseFieldConcrete) ColumnSpan(spans any) *BaseFieldConcrete {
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

func (bf *BaseFieldConcrete) IsDehydrated() bool {
	return bf.DehydratedBool
}

// RetainsState reports whether the field's current value may remain in the
// encrypted draft after this request. It is separate from browser input and
// model projection policy.
func (bf *BaseFieldConcrete) RetainsState() bool {
	return bf.StateRetainedBool
}

func (bf *BaseFieldConcrete) GetLabel() string {
	return bf.LabelStr
}

func (bf *BaseFieldConcrete) GetID() string {
	return bf.IDStr
}

func (bf *BaseFieldConcrete) GetValue() []string {
	return bf.ValueArr
}

func (bf *BaseFieldConcrete) GetName() string {
	return bf.NameStr
}

// GetFormName returns the HTML form name for this field: the gorilla-
// shaped data path that the browser POSTs and the model decodes from.
// Distinct from GetName(), which returns only the bare field name.
func (bf *BaseFieldConcrete) GetFormName() string {
	return bf.DataPathStr
}

// GetTreePath returns this field's unique tree address, used for live-
// update targeting, FieldsMap lookups, and Set/Get path navigation.
func (bf *BaseFieldConcrete) GetTreePath() string {
	return bf.TreePathStr
}

// GetFormIdentifier returns the canonical address used to find this
// field in the form's flat lookup map (FlatForm + FieldsMap).  It's
// the data path when present (every concrete field with a model
// attribute) and the tree path otherwise (presentational layouts and
// the repeater itself, which contribute nothing to the data path but
// still need a stable, unique handle for live updates and Set/Get
// navigation).
//
// This is the single source of truth for "what name should the
// browser send so the server can look this field back up?" — every
// site that renders an HTML form-name attribute OR that keys into
// FlatForm should call this method so the two stay in lockstep.  When
// they drift, live updates start to misfire silently because the
// browser is asking for one address and the server is indexed under
// another.
func (bf *BaseFieldConcrete) GetFormIdentifier() string {
	if bf.DataPathStr != "" {
		return bf.DataPathStr
	}
	return bf.TreePathStr
}

func (bf *BaseFieldConcrete) SetValue(value []string) {
	bf.ValueArr = value
}

func (bf *BaseFieldConcrete) GetAttributes() templ.Attributes {
	return bf.AttributesMap
}

func (bf *BaseFieldConcrete) GetValues() []string {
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

func (bf *BaseFieldConcrete) GetValidationMessages() []string {
	return bf.ValidationMessageArr
}

func (bf *BaseFieldConcrete) ShouldHideRequired() bool {
	return bf.HideRequiredBool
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

// SetReadOnly changes whether the resolved field is read-only, as the form
// does for the key of a repeater row loaded from the record.
func (bf *BaseFieldConcrete) SetReadOnly(readOnly bool) {
	bf.ReadOnlyBool = readOnly
}

func (bf *BaseFieldConcrete) IsInline() bool {
	return bf.InlineBool
}

func (bf *BaseFieldConcrete) GetTooltip() string {
	return bf.TooltipStr
}

func (bf *BaseFieldConcrete) GetDescription() string {
	return bf.DescriptionStr
}

func (bf *BaseFieldConcrete) IsHidden() bool {
	return bf.HiddenBool
}

func (bf *BaseFieldConcrete) GenerateImplicitRules() []rules.IRule {
	var outRules []rules.IRule
	if bf.RequiredBool {
		outRules = append(outRules, rules.Required())
	}
	return outRules
}

// Validate will execute the field level validationf or this field. It runs all rules, and applies the required mutations if rules affect any.
// Implicit rules can't be grabbed from the base field since they are dependent on the actual field, not this embedded struct.
func (bf *BaseFieldConcrete) Validate(ctx ctxrules.ICtxRule, value []string, baseFieldRules []rules.IRule, implicit []rules.IRule) {
	validateLocked := false
	if validator, ok := ctx.(interface{ ShouldValidateLockedFields() bool }); ok {
		validateLocked = validator.ShouldValidateLockedFields()
	}
	// A locked field's rules are skipped, as the user can't change it, but a
	// read-only field that writes its value into the model (Dehydrated)
	// still runs them: that value is saved.
	if (bf.DisabledBool || bf.ReadOnlyBool && !bf.DehydratedBool) && !validateLocked {
		return
	}
	result := RunFieldValidation(ctx, value, baseFieldRules, implicit)
	// Only update RequiredBool from validation results when we actually ran validation.
	// When WillValidate() is false, RunFieldValidation returns NowRequired=false which
	// would incorrectly erase the RequiredBool=true set by the resolver.
	if ctx.WillValidate() {
		bf.RequiredBool = result.NowRequired
	}
	bf.FailedValidationBool = result.Failed
	bf.ValidationMessageArr = result.ValidationMsgs
}
