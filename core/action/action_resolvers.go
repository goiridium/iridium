package action

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/attributes"
	irctx "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/components"
)

// RegisterActionResolvers registers action resolvers for both ActionContext and RecordActionContext[T].
// They construct the action context internally (no getContextFunc), evaluate the resolvables,
// and resolve the embedded button via its own resolver/view pipeline.
func RegisterActionResolvers[T any]() {
	// Generic action context
	bootstrap.RegisterContextResolver[*ActionResolvable[*irctx.ActionContext], *ActionConcrete, *irctx.ActionContext](
		resolvers.ActionResolverAction,
		func(ctx *irctx.ActionContext, v *ActionResolvable[*irctx.ActionContext]) (*ActionConcrete, error) {
			// Default button if none provided
			if v.componententable == nil {
				v.componententable = components.NewButtonResolvable[*irctx.ActionContext]("Action").Label("Action")
			}

			viewComponent := v.componententable.ResolveToConcrete(ctx)
			ac := &ActionConcrete{
				Name:                 v.name,
				Slug:                 v.slug,
				Confirmation:         v.confirmation.Get(ctx),
				Visible:              v.visible.Get(ctx),
				RequiresConfirmation: v.doesRequiresConfirmation.Get(ctx),
			}
			viewComponent.SetAttributes(
				attributes.ActionAttributes(
					ac.Slug, ac.RequiresConfirmation, ac.Confirmation, ctx.GetRequest(),
				),
			)
			ac.ViewComponent = viewComponent.Component()
			return ac, nil
		},
	)

	bootstrap.RegisterContextFactory[*ActionResolvable[*irctx.ActionContext], *irctx.ActionContext](
		resolvers.ActionResolverAction,
		func(w http.ResponseWriter, r *http.Request, _ *ActionResolvable[*irctx.ActionContext]) (*irctx.ActionContext, error) {
			return irctx.NewActionContext(r, w), nil
		},
	)

	// Record-scoped action context
	bootstrap.RegisterContextResolver[*ActionResolvable[*irctx.RecordActionContext[T]], *ActionConcrete, *irctx.RecordActionContext[T]](
		resolvers.ActionResolverAction,
		func(ctx *irctx.RecordActionContext[T], v *ActionResolvable[*irctx.RecordActionContext[T]]) (*ActionConcrete, error) {
			if v.componententable == nil {
				v.componententable = components.NewButtonResolvable[*irctx.RecordActionContext[T]]("Button")
			}

			viewComponent := v.componententable.ResolveToConcrete(ctx)
			ac := &ActionConcrete{
				Name:                 v.name,
				Slug:                 v.slug,
				Confirmation:         v.confirmation.Get(ctx),
				Visible:              v.visible.Get(ctx),
				RequiresConfirmation: v.doesRequiresConfirmation.Get(ctx),
			}
			viewComponent.SetAttributes(
				attributes.ActionAttributes(
					ac.Slug, ac.RequiresConfirmation, ac.Confirmation, ctx.GetRequest(),
				),
			)
			ac.ViewComponent = viewComponent.Component()
			return ac, nil
		},
	)

	bootstrap.RegisterContextFactory[*ActionResolvable[*irctx.RecordActionContext[T]], *irctx.RecordActionContext[T]](
		resolvers.ActionResolverAction,
		func(w http.ResponseWriter, r *http.Request, _ *ActionResolvable[*irctx.RecordActionContext[T]]) (*irctx.RecordActionContext[T], error) {
			return irctx.NewRecordActionContext[T](r, w), nil
		},
	)
}
