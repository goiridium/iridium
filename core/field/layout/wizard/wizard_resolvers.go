package wizard

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
)

// RegisterWizardResolvers wires up the resolvable-to-concrete pipeline for
// both the wizard container and individual steps.
func RegisterWizardResolvers[T core.Model]() {
	registerWizardResolverOnce[*WizardResolvable[T]](func() {
		registerWizardResolvers[T]()
	})
}

func registerWizardResolvers[T core.Model]() {
	registry.RegisterContextResolver[*WizardResolvable[T], *WizardConcrete, *ctxform.Field[T]](
		resolvers.WizardResolver,
		func(ctx *ctxform.Field[T], v *WizardResolvable[T]) (*WizardConcrete, error) {
			return &WizardConcrete{
				BaseFormFieldLayoutConcrete: registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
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
	registry.RegisterContextResolver[*WizardStepResolvable[T], *WizardStepConcrete, *ctxform.Field[T]](
		resolvers.WizardStepResolver,
		func(ctx *ctxform.Field[T], v *WizardStepResolvable[T]) (*WizardStepConcrete, error) {
			return &WizardStepConcrete{
				BaseFormFieldLayoutConcrete: registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				LabelStr:       v.LabelStr.Get(ctx),
				DescriptionStr: v.DescriptionStr.Get(ctx),
				IconObj:        v.IconObj.Get(ctx),
			}, nil
		},
	)
}
