package actions

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterActionResolver[Context context.CustomContext]() {
	bootstrap.RegisterContextResolver[*ActionResolvable[Context], *ActionConcrete, Context](
		resolvers.BaseActionResolver, func(ctx Context, ar *ActionResolvable[Context]) (*ActionConcrete, error) {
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
			for key, value := range att {
				ac.AttributeMap[key] = value
			}
			return ac, nil
		},
	)
}
