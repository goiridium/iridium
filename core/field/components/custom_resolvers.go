package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	field2 "github.com/iridiumgo/iridium/core/field"
)

func RegisterCustomResolvers[T core.Model]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*CustomResolvable[T], *CustomConcrete, *ctxPage.Field[T]](
		resolvers.CustomResolver, func(ctx *ctxPage.Field[T], v *CustomResolvable[T]) (*CustomConcrete, error) {
			cc := &CustomConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				TemplComponent:        v.TemplComponent.Get(ctx),
			}
			cc.FailedValidationBool, cc.ValidationMessageArr = field2.RunFieldValidation(ctx, cc.ValueArr, v.UserDefinedRules.GetRuleList(), cc.GenerateImplicitRules())
			return cc, nil
		},
	)
}
