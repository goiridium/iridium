package field

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/form/formConfig"
	"github.com/iridiumgo/iridium/core/tools"
)

type BaseFieldResolvable[T core.Model] struct {
	*UserDefinedRules[T]
	RelationshipObj             Relationship
	IDStr                       string
	Name                        string
	FormPathNameStr             string
	HiddenBool                  tools.Resolvable[*ctxForm.Field[T], bool]
	RequiredBool                tools.Resolvable[*ctxForm.Field[T], bool]
	LabelStr                    tools.Resolvable[*ctxForm.Field[T], string]
	TooltipStr                  tools.Resolvable[*ctxForm.Field[T], string]
	DescriptionStr              tools.Resolvable[*ctxForm.Field[T], string]
	InlineBool                  tools.Resolvable[*ctxForm.Field[T], bool]
	ColumnSpanMap               tools.Resolvable[*ctxForm.Field[T], map[string]int]
	DefaultValueArr             tools.Resolvable[*ctxForm.Field[T], []string]
	DisabledBool                tools.Resolvable[*ctxForm.Field[T], bool]
	ReadOnlyBool                tools.Resolvable[*ctxForm.Field[T], bool]
	AttributesMap               tools.Resolvable[*ctxForm.Field[T], templ.Attributes]
	MutateStateBeforeValidateFn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	MutateStateBeforeFillFn     func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	AfterStateUpdatedFn         func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	ParentLayout                *BaseFormFieldLayoutResolvable[T]
}

func NewBaseFieldResolvable[T core.Model](name string) *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		IDStr:                       fieldUtil.SanitizeNameToId(name),
		Name:                        name,
		HiddenBool:                  tools.Resolvable[*ctxForm.Field[T], bool]{StaticValue: false, IsStatic: true},
		LabelStr:                    tools.Resolvable[*ctxForm.Field[T], string]{StaticValue: name, IsStatic: true},
		ColumnSpanMap:               tools.Resolvable[*ctxForm.Field[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		DefaultValueArr:             tools.Resolvable[*ctxForm.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		UserDefinedRules:            NewUserDefinedRules[T](),
		AttributesMap:               tools.Resolvable[*ctxForm.Field[T], templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		MutateStateBeforeValidateFn: func(state []string, ctx *ctxForm.Field[T]) ([]string, error) { return state, nil },
		MutateStateBeforeFillFn:     func(state []string, ctx *ctxForm.Field[T]) ([]string, error) { return state, nil },
		AfterStateUpdatedFn:         func(state []string, ctx *ctxForm.Field[T]) ([]string, error) { return state, nil },
	}
}

func (bf *BaseFieldResolvable[T]) GetId() string {
	return bf.IDStr
}

func (bf *BaseFieldResolvable[T]) GetName() string {
	return bf.Name
}

func (bf *BaseFieldResolvable[T]) GetFullPathName() string {
	return bf.FormPathNameStr
}

func (bf *BaseFieldResolvable[T]) IGetDefaultValue() []string {
	return []string{}
}

func (bf *BaseFieldResolvable[T]) Copy() *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		IDStr:                       bf.IDStr,
		Name:                        bf.Name,
		FormPathNameStr:             bf.FormPathNameStr,
		RequiredBool:                bf.RequiredBool,
		LabelStr:                    bf.LabelStr,
		ColumnSpanMap:               bf.ColumnSpanMap,
		DefaultValueArr:             bf.DefaultValueArr,
		DisabledBool:                bf.DisabledBool,
		ReadOnlyBool:                bf.ReadOnlyBool,
		UserDefinedRules:            bf.UserDefinedRules,
		RelationshipObj:             bf.RelationshipObj,
		AttributesMap:               bf.AttributesMap,
		MutateStateBeforeValidateFn: bf.MutateStateBeforeValidateFn,
		MutateStateBeforeFillFn:     bf.MutateStateBeforeFillFn,
		AfterStateUpdatedFn:         bf.AfterStateUpdatedFn,
		InlineBool:                  bf.InlineBool,
		TooltipStr:                  bf.TooltipStr,
		DescriptionStr:              bf.DescriptionStr,
	}
}

func (r *BaseFieldResolvable[T]) ISetNestedPrefixKey(prefix string) {
	r.FormPathNameStr = prefix + formConfig.NestedDelimiter + r.FormPathNameStr
}

func (r *BaseFieldResolvable[T]) ISetRelationshipPrefixKey(prefix string) {
	r.FormPathNameStr = prefix + formConfig.RelationDelimiter + r.FormPathNameStr
}

// ISetFormPathName overrides the field's full HTML form name (and tree path).
// Used by the repeater to inject a gorilla/form-compatible terminal segment
// (e.g. "Nested[0].Whatever") so the encoded data round-trips into a slice
// when the form is decoded.  The last "::" segment of FormPathNameStr is what
// ParseFormToGorilla strips down to before handing off to the gorilla decoder.
func (r *BaseFieldResolvable[T]) ISetFormPathName(path string) {
	r.FormPathNameStr = path
}

// GetFieldRelationship returns a map of relationship names that this field
// requires.  When a Relationship struct is set on the field, its Name is used
// directly.  As a backward-compatible fallback, dotted field names such as
// "Car[0].Make" are parsed to extract the relationship name ("Car").
func (r *BaseFieldResolvable[T]) GetFieldRelationship() map[string]any {
	out := make(map[string]any)

	// Prefer the explicit Relationship struct when it has been set.
	if r.RelationshipObj.Name != "" {
		out[r.RelationshipObj.Name] = nil
		return out
	}

	// Fallback: parse relationship from dotted field name.
	name := r.GetName()
	if !strings.Contains(name, ".") {
		return out
	}

	first := strings.Split(name, ".")[0]

	// Strip array index: Car[0] → Car
	if i := strings.Index(first, "["); i != -1 {
		first = first[:i]
	}

	out[first] = nil
	return out
}

func (r *BaseFieldResolvable[T]) IDisable() {
	tools.SetFieldValue(&r.DisabledBool, true)
}

// GetAfterStateUpdated returns your AfterStateUpdated callback method.
func (r *BaseFieldResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

// GetMutateStateBeforeValidate returns your MutateStateBeforeValidate callback method.
func (ir *BaseFieldResolvable[T]) GetMutateStateBeforeValidate() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return ir.MutateStateBeforeValidateFn
}

// GetMutateStateBeforeFill returns your MutateStateBeforeFill callback method.
func (ir *BaseFieldResolvable[T]) GetMutateStateBeforeFill() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return ir.MutateStateBeforeFillFn
}

func (br *BaseFieldResolvable[T]) ISetParentLayout(layout *BaseFormFieldLayoutResolvable[T]) {
	br.ParentLayout = layout
}

// Build path by walking up the tree
func (bf *BaseFieldResolvable[T]) GetFormPathNameStr() string {
	// If cached, return it
	if bf.FormPathNameStr != "" {
		return bf.FormPathNameStr
	}

	// Build path by walking up the parent chain
	if bf.ParentLayout == nil {
		bf.FormPathNameStr = bf.Name
	} else {
		parentPath := bf.ParentLayout.GetFormPathNameStr()
		if parentPath == "" {
			bf.FormPathNameStr = bf.Name
		} else {
			bf.FormPathNameStr = parentPath + formConfig.NestedDelimiter + bf.Name
		}
	}

	return bf.FormPathNameStr
}
