package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type RangeResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	MaxFloat  util.Resolvable[*context.FieldContext[T], float32]
	MinFloat  util.Resolvable[*context.FieldContext[T], float32]
	StepFloat util.Resolvable[*context.FieldContext[T], float32]
}

func NewRangeResolvable[T any](name string) *RangeResolvable[T] {
	return &RangeResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
		MaxFloat:                util.Resolvable[*context.FieldContext[T], float32]{IsStatic: true, StaticValue: 100},
		MinFloat:                util.Resolvable[*context.FieldContext[T], float32]{IsStatic: true, StaticValue: 0},
		StepFloat:               util.Resolvable[*context.FieldContext[T], float32]{IsStatic: true, StaticValue: 1},
	}
}

// Local Setters
func (rf *RangeResolvable[T]) Max(max float32) *RangeResolvable[T] {
	util.SetFieldValue(&rf.MaxFloat, max)
	return rf
}

func (rf *RangeResolvable[T]) MaxFn(fn func(fieldContext *context.FieldContext[T]) float32) *RangeResolvable[T] {
	util.SetFieldValue(&rf.MaxFloat, fn)
	return rf
}

func (rf *RangeResolvable[T]) Min(min float32) *RangeResolvable[T] {
	util.SetFieldValue(&rf.MinFloat, min)
	return rf
}

func (rf *RangeResolvable[T]) MinFn(fn func(fieldContext *context.FieldContext[T]) float32) *RangeResolvable[T] {
	util.SetFieldValue(&rf.MinFloat, fn)
	return rf
}

func (rf *RangeResolvable[T]) Step(step float32) *RangeResolvable[T] {
	util.SetFieldValue(&rf.StepFloat, step)
	return rf
}

func (rf *RangeResolvable[T]) StepFn(fn func(fieldContext *context.FieldContext[T]) float32) *RangeResolvable[T] {
	util.SetFieldValue(&rf.StepFloat, fn)
	return rf
}

func (rg *RangeResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Form Hooks
func (rf *RangeResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *RangeResolvable[T] {
	rf.AfterStateHydratedFn = fn
	return rf

}

func (rf *RangeResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return rf.AfterStateHydratedFn
}

func (rf *RangeResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *RangeResolvable[T] {
	rf.AfterStateUpdatedFn = fn
	return rf
}

func (rf *RangeResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return rf.AfterStateUpdatedFn
}

func (rf *RangeResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*RangeResolvable[T], *RangeConcrete, *context.FieldContext[T]](
		ctx, resolvers.RangeResolver, rf,
	)
}

// Copy
func (rf *RangeResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &RangeResolvable[T]{
		BaseFormFieldResolvable: rf.BaseFormFieldResolvable.Copy(),
		MaxFloat:                rf.MaxFloat,
		MinFloat:                rf.MinFloat,
		StepFloat:               rf.StepFloat,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// END GENERATED METHODS
