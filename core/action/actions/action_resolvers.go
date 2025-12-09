package actions

import (
	"errors"
	"fmt"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/blocks"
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

			resolver := ar.SlugResolver
			slug, err := resolver(ac.SlugStr)(ctx.GetRequest())
			if err != nil {
				return nil, errors.New(fmt.Sprint("Failed to resolve slug: ", err))
			}

			var att map[string]any
			if ar.CallbackFn != nil {
				att = attributes.ActionAttributes(slug, requiresConfirmation,
					confirmationMessage, confirmationTitle, ctx.GetPanelPath(),
				)
			}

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

	// Also register button resolver
	blocks.RegisterButtonResolversWithContext[ButtonContext]()
}
