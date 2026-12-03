package repeater

import (
	"errors"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/routes"
)

func RegisterRepeaterResolvers[T core.Model]() {
	registerRepeaterResolverOnce[*RepeaterResolvable[T]](func() {
		registerRepeaterResolvers[T]()
	})
}

func registerRepeaterResolvers[T core.Model]() {
	registry.RegisterContextResolver[*RepeaterResolvable[T], *RepeaterConcrete, *ctxform.Field[T]](
		resolvers.RepeaterResolver, func(ctx *ctxform.Field[T], v *RepeaterResolvable[T]) (*RepeaterConcrete, error) {
			rc := &RepeaterConcrete{
				BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
				DuplicableBool:              v.DuplicableBool.Get(ctx),
				DeletableBool:               v.DeletableBool.Get(ctx),
				CollapsibleBool:             v.CollapsibleBool.Get(ctx),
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
			rc.LiveRoute = ctx.PanelPath() + route + routes.FormLiveRoute

			return rc, nil
		},
	)
	RegisterRepeaterCardResolvers[T]()
}
