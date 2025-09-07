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
	bootstrap.RegisterContextResolver[*ActionResolvable[*irctx.ActionContext], IActionConcrete, *irctx.ActionContext](
		resolvers.ActionResolverAction,
		func(ctx *irctx.ActionContext, v *ActionResolvable[*irctx.ActionContext]) (IActionConcrete, error) {
			// Default button if none provided
			if v.componententable == nil {
				v.componententable = components.NewButtonResolvable[*irctx.ActionContext]("Action").Label("Action")
			}

			ac := &ActionConcrete{
				Name:                 v.name,
				Slug:                 v.slug,
				Confirmation:         v.confirmation.Get(ctx),
				Visible:              v.visible.Get(ctx),
				RequiresConfirmation: v.doesRequiresConfirmation.Get(ctx),
				// Resolve embedded button to a component using (w,r) at render time; here we just keep a placeholder.
				ViewComponent: v.componententable.ResolveToComponent(ctx),
			}
			ac.Attributes = attributes.ActionAttributes(
				ac.Slug, ac.RequiresConfirmation, ac.Confirmation, ctx.GetRequest(),
			)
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
	bootstrap.RegisterContextResolver[*ActionResolvable[*irctx.RecordActionContext[T]], IActionConcrete, *irctx.RecordActionContext[T]](
		resolvers.ActionResolverRecordAction,
		func(ctx *irctx.RecordActionContext[T], v *ActionResolvable[*irctx.RecordActionContext[T]]) (IActionConcrete, error) {
			if v.componententable == nil {
				v.componententable = components.NewButtonResolvable[*irctx.RecordActionContext[T]]("Button")
			}

			ac := &ActionConcrete{
				Name:                 v.name,
				Slug:                 v.slug,
				Confirmation:         v.confirmation.Get(ctx),
				Visible:              v.visible.Get(ctx),
				RequiresConfirmation: v.doesRequiresConfirmation.Get(ctx),
				ViewComponent:        v.componententable.ResolveToComponent(ctx),
			}
			ac.Attributes = attributes.ActionAttributes(
				ac.Slug, ac.RequiresConfirmation, ac.Confirmation, ctx.GetRequest(),
			)
			return ac, nil
		},
	)

	bootstrap.RegisterContextFactory[*ActionResolvable[*irctx.RecordActionContext[T]], *irctx.RecordActionContext[T]](
		resolvers.ActionResolverRecordAction,
		func(w http.ResponseWriter, r *http.Request, _ *ActionResolvable[*irctx.RecordActionContext[T]]) (*irctx.RecordActionContext[T], error) {
			return irctx.NewRecordActionContext[T](r, w), nil
		},
	)
}
