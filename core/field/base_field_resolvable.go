package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/tools"
)

// BaseFieldResolvable is the common root struct of every form field.
// It contains general information all form field types need to share
type BaseFieldResolvable[T core.Model] struct {
	fieldNode
	*UserDefinedRules[T]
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
}

func NewBaseFieldResolvable[T core.Model](name string) *BaseFieldResolvable[T] {
	RegisterBaseFieldResolver[T]()
	return &BaseFieldResolvable[T]{
		fieldNode: fieldNode{
			IDStr:          fieldUtil.SanitizeNameToID(name),
			Name:           name,
			DataSegmentStr: name,
		},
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

// FieldNode returns the field's name and its place in its form.
func (bf *BaseFieldResolvable[T]) FieldNode() *FieldNode {
	return (*FieldNode)(&bf.fieldNode)
}

func (bf *BaseFieldResolvable[T]) Copy() *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		fieldNode:                   copyFieldNode(&bf.fieldNode),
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
