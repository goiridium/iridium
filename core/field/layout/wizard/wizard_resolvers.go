package wizard

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
)

// RegisterWizardResolvers wires up the resolvable-to-concrete pipeline for
// both the wizard container and individual steps.
func RegisterWizardResolvers[T core.Model]() {
	registerWizardResolverOnce[*WizardResolvable[T]](func() {
		registerWizardResolvers[T]()
	})
}

func registerWizardResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*WizardResolvable[T], *WizardConcrete, *ctxForm.Field[T]](
		resolvers.WizardResolver,
		func(ctx *ctxForm.Field[T], v *WizardResolvable[T]) (*WizardConcrete, error) {
			return &WizardConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				SkippableBool:  v.SkippableBool.Get(ctx),
				SubmitLabelStr: v.SubmitLabelStr.Get(ctx),
				NextLabelStr:   v.NextLabelStr.Get(ctx),
				BackLabelStr:   v.BackLabelStr.Get(ctx),
			}, nil
		},
	)
	RegisterWizardStepResolvers[T]()
}

func RegisterWizardStepResolvers[T core.Model]() {
	registerWizardResolverOnce[*WizardStepResolvable[T]](func() {
		registerWizardStepResolvers[T]()
	})
}

func registerWizardStepResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*WizardStepResolvable[T], *WizardStepConcrete, *ctxForm.Field[T]](
		resolvers.WizardStepResolver,
		func(ctx *ctxForm.Field[T], v *WizardStepResolvable[T]) (*WizardStepConcrete, error) {
			return &WizardStepConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				LabelStr:       v.LabelStr.Get(ctx),
				DescriptionStr: v.DescriptionStr.Get(ctx),
				IconObj:        v.IconObj.Get(ctx),
			}, nil
		},
	)
}
