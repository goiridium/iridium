package repeater

import (
	"errors"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/network/routes"
)

func RegisterRepeaterResolvers[T core.Model]() {
	registerRepeaterResolverOnce[*RepeaterResolvable[T]](func() {
		registerRepeaterResolvers[T]()
	})
}

func registerRepeaterResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*RepeaterResolvable[T], *RepeaterConcrete, *ctxForm.Field[T]](
		resolvers.RepeaterResolver, func(ctx *ctxForm.Field[T], v *RepeaterResolvable[T]) (*RepeaterConcrete, error) {
			rc := &RepeaterConcrete{
				BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
				DuplicateableBool:           v.DuplicateableBool.Get(ctx),
				DeleteableBool:              v.DeleteableBool.Get(ctx),
				CollapsableBool:             v.CollapsableBool.Get(ctx),
				ReorderableBool:             v.ReorderableBool.Get(ctx),
				MinCount:                    v.MinCardCount.Get(&ctx.FormSubmit),
				MaxCount:                    v.MaxCardCount.Get(&ctx.FormSubmit),
			}

			// Resolve the live route once so the templ can stamp it onto
			// the host <div>'s hx-post. Everything else (hx-trigger,
			// hx-include, hx-target) is hard-coded in the templ for
			// clarity - see repeater.templ.
			if v.SlugResolver == nil {
				return nil, errors.New("repeater: SlugResolver was never set; was this field added to a form?")
			}
			route, err := v.SlugResolver(ctx)
			if err != nil {
				return nil, err
			}
			rc.LiveRoute = ctx.GetPanelPath() + route + routes.FormLiveRoute

			return rc, nil
		},
	)
	RegisterRepeaterCardResolvers[T]()
}
