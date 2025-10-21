package actions

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterActionResolver[Context context.CustomContext]() {
	RegisterActionResolverDisparate[Context, Context]()
}

func RegisterActionResolverDisparate[RoutingContext context.CustomContext, ButtonContext context.CustomContext]() {
	bootstrap.RegisterContextResolver[*ActionResolvable[RoutingContext, ButtonContext], *ActionConcrete, ButtonContext](
		resolvers.BaseActionResolver, func(ctx ButtonContext, ar *ActionResolvable[RoutingContext, ButtonContext]) (*ActionConcrete, error) {
			ac := &ActionConcrete{
				ButtonObj:   *ar.ButtonObj.ResolveToConcrete(ctx),
				ActionRoute: ar.ActionRoute,
			}
			requiresConfirmation := ac.ButtonObj.RequiresConfirmationBool
			confirmationMessage := ac.ButtonObj.ConfirmationMessageStr
			confirmationTitle := ac.ButtonObj.ConfirmationTitleStr

			att := attributes.ActionAttributes(ac.SlugStr, requiresConfirmation,
				confirmationMessage, confirmationTitle, ctx.GetPanelPath(),
			)
			// Merge with user's attributes
			if ac.ButtonObj.AttributesMap == nil {
				ac.ButtonObj.AttributesMap = make(templ.Attributes)
			}
			for key, value := range att {
				ac.ButtonObj.AttributesMap[key] = value
			}
			return ac, nil
		},
	)
}
