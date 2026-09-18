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

// BaseFieldResolvable is the common root struct of every form field.
// It contains general information all form field types need to share
type BaseFieldResolvable[T core.Model] struct {
	*UserDefinedRules[T]
	RelationshipObj Relationship
	IDStr           string
	Name            string
	// DataSegmentStr is what this field contributes to its descendants'
	// data paths. For leaf fields it's the field's own name. For
	// presentational layouts it's empty (they're transparent - see
	// NewBaseFormFieldLayoutResolvable, which clears the segment).
	// For data-shaping layouts (repeater cards) it's "<RepeaterName>[<Index>]".
	DataSegmentStr string
	// DataPathStr / TreePathStr are lazy caches of the full path
	// computed by walking up the parent chain. Set on first read.
	DataPathStr                 string
	TreePathStr                 string
	HiddenBool                  tools.Resolvable[*ctxForm.Field[T], bool]
	RequiredBool                tools.Resolvable[*ctxForm.Field[T], bool]
	HideRequiredBool            tools.Resolvable[*ctxForm.Field[T], bool]
	LabelStr                    tools.Resolvable[*ctxForm.Field[T], string]
	TooltipStr                  tools.Resolvable[*ctxForm.Field[T], string]
	DescriptionStr              tools.Resolvable[*ctxForm.Field[T], string]
	InlineBool                  tools.Resolvable[*ctxForm.Field[T], bool]
	ColumnSpanMap               tools.Resolvable[*ctxForm.Field[T], map[string]int]
	DefaultValueArr             tools.Resolvable[*ctxForm.Field[T], []string]
	DisabledBool                tools.Resolvable[*ctxForm.Field[T], bool]
	ReadOnlyBool                tools.Resolvable[*ctxForm.Field[T], bool]
	StateRetainedBool           tools.Resolvable[*ctxForm.Field[T], bool]
	DehydratedBool              tools.Resolvable[*ctxForm.Field[T], bool]
	BroadcastBool               tools.Resolvable[*ctxForm.Field[T], bool]
	AttributesMap               tools.Resolvable[*ctxForm.Field[T], templ.Attributes]
	FormatStateUsingFn          func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	MutateStateBeforeValidateFn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	MutateStateBeforeFillFn     func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	AfterStateUpdatedFn         func(state []string, ctx *ctxForm.Field[T]) ([]string, error)
	ParentLayout                *BaseFormFieldLayoutResolvable[T]
}

func NewBaseFieldResolvable[T core.Model](name string) *BaseFieldResolvable[T] {
	RegisterBaseFieldResolver[T]()
	return &BaseFieldResolvable[T]{
		IDStr:                       fieldUtil.SanitizeNameToID(name),
		Name:                        name,
		DataSegmentStr:              name,
		HiddenBool:                  tools.Resolvable[*ctxForm.Field[T], bool]{StaticValue: false, IsStatic: true},
		HideRequiredBool:            tools.Resolvable[*ctxForm.Field[T], bool]{StaticValue: false, IsStatic: true},
		LabelStr:                    tools.Resolvable[*ctxForm.Field[T], string]{StaticValue: name, IsStatic: true},
		ColumnSpanMap:               tools.Resolvable[*ctxForm.Field[T], map[string]int]{StaticValue: nil, IsStatic: true},
		DefaultValueArr:             tools.Resolvable[*ctxForm.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		StateRetainedBool:           tools.Resolvable[*ctxForm.Field[T], bool]{StaticValue: true, IsStatic: true},
		DehydratedBool:              tools.Resolvable[*ctxForm.Field[T], bool]{StaticValue: false, IsStatic: true},
		BroadcastBool:               tools.Resolvable[*ctxForm.Field[T], bool]{StaticValue: false, IsStatic: true},
		UserDefinedRules:            NewUserDefinedRules[T](),
		AttributesMap:               tools.Resolvable[*ctxForm.Field[T], templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		FormatStateUsingFn:          func(state []string, ctx *ctxForm.Field[T]) ([]string, error) { return state, nil },
		MutateStateBeforeValidateFn: func(state []string, ctx *ctxForm.Field[T]) ([]string, error) { return state, nil },
		MutateStateBeforeFillFn:     func(state []string, ctx *ctxForm.Field[T]) ([]string, error) { return state, nil },
		AfterStateUpdatedFn:         func(state []string, ctx *ctxForm.Field[T]) ([]string, error) { return state, nil },
	}
}

func (bf *BaseFieldResolvable[T]) GetID() string {
	return bf.IDStr
}

func (bf *BaseFieldResolvable[T]) GetName() string {
	return bf.Name
}

func (bf *BaseFieldResolvable[T]) GetDefaultValue() []string {
	return []string{}
}

func (bf *BaseFieldResolvable[T]) Copy() *BaseFieldResolvable[T] {
	// DataPathStr and TreePathStr are intentionally NOT copied - they're
	// lazy caches of the field's address in its tree. The copy is going
	// to be placed somewhere new (typically a fresh repeater card), so
	// its paths must be recomputed from the new parent chain. Carrying
	// the source's cached paths would produce the wrong answer in the
	// destination tree.
	//
	// DataSegmentStr IS copied - it's a per-field declaration of what
	// this node contributes to the data path (its own name for leaves,
	// "" for transparent layouts, "<RepeaterName>[<i>]" for opaque
	// cards) and stays valid in the new tree position.
	return &BaseFieldResolvable[T]{
		IDStr:                       bf.IDStr,
		Name:                        bf.Name,
		DataSegmentStr:              bf.DataSegmentStr,
		HiddenBool:                  bf.HiddenBool,
		RequiredBool:                bf.RequiredBool,
		HideRequiredBool:            bf.HideRequiredBool,
		LabelStr:                    bf.LabelStr,
		ColumnSpanMap:               bf.ColumnSpanMap,
		DefaultValueArr:             bf.DefaultValueArr,
		DisabledBool:                bf.DisabledBool,
		ReadOnlyBool:                bf.ReadOnlyBool,
		StateRetainedBool:           bf.StateRetainedBool,
		DehydratedBool:              bf.DehydratedBool,
		BroadcastBool:               bf.BroadcastBool,
		UserDefinedRules:            bf.UserDefinedRules.Copy(),
		RelationshipObj:             bf.RelationshipObj,
		AttributesMap:               bf.AttributesMap,
		FormatStateUsingFn:          bf.FormatStateUsingFn,
		MutateStateBeforeValidateFn: bf.MutateStateBeforeValidateFn,
		MutateStateBeforeFillFn:     bf.MutateStateBeforeFillFn,
		AfterStateUpdatedFn:         bf.AfterStateUpdatedFn,
		InlineBool:                  bf.InlineBool,
		TooltipStr:                  bf.TooltipStr,
		DescriptionStr:              bf.DescriptionStr,
	}
}

// SetDataPath overrides the field's HTML form name (the gorilla-shaped
// path). The repeater uses this when stamping cards to inject the slice
// index (e.g. "Items[0].Name") that gorilla/form needs for slice decoding.
// You almost never want to call this from end-user code - the path is
// otherwise computed automatically by walking the parent layout chain.
func (r *BaseFieldResolvable[T]) SetDataPath(path string) {
	r.DataPathStr = path
}

// SetTreePath overrides the field's tree-unique identifier. The
// repeater uses this in tandem with SetDataPath to give each card's
// inner fields a unique TreePath
func (r *BaseFieldResolvable[T]) SetTreePath(path string) {
	r.TreePathStr = path
}

// GetFieldRelationship returns a map of relationship names that this field
// requires. When a Relationship struct is set on the field, its Name is used
// directly. As a backward-compatible fallback, dotted field names such as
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

func (r *BaseFieldResolvable[T]) Disable() {
	tools.SetFieldValue(&r.DisabledBool, true)
}

// DoNotRetainState excludes this field's value from encrypted draft state.
// The field may still accept its current request value, but that value is
// consumed during the request and is not echoed by a later form render.
func (r *BaseFieldResolvable[T]) DoNotRetainState() {
	tools.SetFieldValue(&r.StateRetainedBool, false)
}

// DoNotRetainStateFn makes state retention an authenticated, request-scoped
// field policy. The resolved policy is carried into the submission contract.
func (r *BaseFieldResolvable[T]) DoNotRetainStateFn(fn func(ctx *ctxForm.Field[T]) bool) {
	tools.SetFieldValue(&r.StateRetainedBool, func(ctx *ctxForm.Field[T]) bool {
		return !fn(ctx)
	})
}

// GetAfterStateUpdated returns your AfterStateUpdated callback method.
func (r *BaseFieldResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

// GetFormatStateUsing returns the presentation formatter that runs whenever the field resolves.
func (ir *BaseFieldResolvable[T]) GetFormatStateUsing() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return ir.FormatStateUsingFn
}

// GetMutateStateBeforeValidate returns your MutateStateBeforeValidate callback method.
func (ir *BaseFieldResolvable[T]) GetMutateStateBeforeValidate() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return ir.MutateStateBeforeValidateFn
}

// GetMutateStateBeforeFill returns your MutateStateBeforeFill callback method.
func (ir *BaseFieldResolvable[T]) GetMutateStateBeforeFill() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return ir.MutateStateBeforeFillFn
}

func (br *BaseFieldResolvable[T]) SetParentLayout(layout *BaseFormFieldLayoutResolvable[T]) {
	br.ParentLayout = layout
}

// GetDataPathStr returns the HTML form name for this field: the gorilla-
// shaped path that the browser POSTs and the gorilla/form decoder uses
// to project values back onto the model.
//
// Walks up the parent-layout chain. Each node contributes its
// DataSegmentStr (the field name for leaves, "" for transparent
// layouts, "<RepeaterName>[<i>]" for repeater cards); segments are
// joined with ".". Transparent layouts vanish from the path because
// their segment is empty and the join skips empties.
func (bf *BaseFieldResolvable[T]) GetDataPath() string {
	if bf.DataPathStr != "" {
		return bf.DataPathStr
	}

	prefix := ""
	if bf.ParentLayout != nil {
		prefix = bf.ParentLayout.GetDataPath()
	}

	if bf.DataSegmentStr == "" {
		// Transparent - pass through. Don't cache an empty result as
		// the final answer because that would prevent any future
		// SetCardPosition or similar pre-stamp from taking effect on
		// the same instance (defence in depth; the constructor sets
		// DataSegmentStr exactly once today).
		return prefix
	}

	if prefix == "" {
		bf.DataPathStr = bf.DataSegmentStr
	} else {
		bf.DataPathStr = prefix + formConfig.DataPathDelimiter + bf.DataSegmentStr
	}
	return bf.DataPathStr
}

// GetTreePathStr returns this field's unique address in the form tree.
// Every layout contributes its name (or, for repeater cards, its "[i]"
// index) - so two fields named "Description" living in two different
// tabs end up with different tree paths. Used as the FieldsMap key,
// the live-update target identifier, and the Set/Get path navigator.
func (bf *BaseFieldResolvable[T]) GetTreePath() string {
	if bf.TreePathStr != "" {
		return bf.TreePathStr
	}

	prefix := ""
	if bf.ParentLayout != nil {
		prefix = bf.ParentLayout.GetTreePath()
	}
	if prefix == "" {
		bf.TreePathStr = bf.Name
	} else {
		bf.TreePathStr = prefix + formConfig.NestedDelimiter + bf.Name
	}
	return bf.TreePathStr
}
