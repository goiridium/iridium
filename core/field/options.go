package field

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/words"
)

// fieldOptions are a field's settings and state hooks. They are keyed by the
// field's context type C, *ctxform.Field[T]: C is a pointer, so Go compiles
// the code that reads them once for every model, where keyed by the model
// it would compile it again for each.
//
// MutateStateBeforeValidateFn, MutateStateBeforeFillFn and AfterStateUpdatedFn
// are nil until the app sets them: a request resolves a field for its hook, and
// the form again after it, only where there is one.
type fieldOptions[C ctxbase.CustomContext] struct {
	HiddenBool                  tools.Resolvable[C, bool]
	RequiredBool                tools.Resolvable[C, bool]
	HideRequiredBool            tools.Resolvable[C, bool]
	LabelStr                    tools.Resolvable[C, string]
	TooltipStr                  tools.Resolvable[C, string]
	DescriptionStr              tools.Resolvable[C, string]
	InlineBool                  tools.Resolvable[C, bool]
	ColumnSpanMap               tools.Resolvable[C, map[string]int]
	DefaultValueArr             tools.Resolvable[C, []string]
	DisabledBool                tools.Resolvable[C, bool]
	ReadOnlyBool                tools.Resolvable[C, bool]
	StateRetainedBool           tools.Resolvable[C, bool]
	DehydratedBool              tools.Resolvable[C, bool]
	BroadcastBool               tools.Resolvable[C, bool]
	AttributesMap               tools.Resolvable[C, templ.Attributes]
	FormatStateUsingFn          func(state []string, ctx C) ([]string, error)
	MutateStateBeforeValidateFn func(state []string, ctx C) ([]string, error)
	MutateStateBeforeFillFn     func(state []string, ctx C) ([]string, error)
	AfterStateUpdatedFn         func(state []string, ctx C) ([]string, error)
}

func newFieldOptions[C ctxbase.CustomContext](name string) fieldOptions[C] {
	return fieldOptions[C]{
		HiddenBool:         tools.Resolvable[C, bool]{StaticValue: false, IsStatic: true},
		HideRequiredBool:   tools.Resolvable[C, bool]{StaticValue: false, IsStatic: true},
		LabelStr:           tools.Resolvable[C, string]{StaticValue: words.Label(name), IsStatic: true},
		ColumnSpanMap:      tools.Resolvable[C, map[string]int]{StaticValue: nil, IsStatic: true},
		DefaultValueArr:    tools.Resolvable[C, []string]{StaticValue: []string{}, IsStatic: true},
		StateRetainedBool:  tools.Resolvable[C, bool]{StaticValue: true, IsStatic: true},
		DehydratedBool:     tools.Resolvable[C, bool]{StaticValue: false, IsStatic: true},
		BroadcastBool:      tools.Resolvable[C, bool]{StaticValue: false, IsStatic: true},
		AttributesMap:      tools.Resolvable[C, templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		FormatStateUsingFn: func(state []string, ctx C) ([]string, error) { return state, nil },
	}
}

// formFieldOptions are a form field's live settings, keyed by its context
// type as fieldOptions are.
type formFieldOptions[C ctxbase.CustomContext] struct {
	LiveBool tools.Resolvable[C, bool]
	// LiveOnBlurBool sends a live field's change when the user leaves the
	// field instead of while they type.
	LiveOnBlurBool tools.Resolvable[C, bool]
	DebounceMsInt  tools.Resolvable[C, uint]
	// ValidationMessagesMap is the field's own wording for validation
	// messages, by catalogue key (ValidationMessages).
	ValidationMessagesMap tools.Resolvable[C, map[string]string]
}

// canRunLiveCallback checks to see if the field is able to run a live callback
// This is a check against unwanted request attempting to run live callbacks on fields they shouldn't be able to.
// This could be because the field is disabled, or the live callback is disabled for a particular user, etc.
func canRunLiveCallback[C ctxbase.CustomContext](o *fieldOptions[C], fo *formFieldOptions[C], ctx C) bool {
	isDisabled := o.DisabledBool.Get(ctx)
	isReadOnly := o.ReadOnlyBool.Get(ctx)
	isLive := fo.LiveBool.Get(ctx)
	return isLive && !(isDisabled || isReadOnly)
}
