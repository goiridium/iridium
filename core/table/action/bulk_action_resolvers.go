package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterBulkActionResolvers[T core.Model]() {
	// Register base action resolver for bulk action context.
	actions.RegisterActionResolver[*context.Table[T]]()

	actions.RegisterActionResolverDisparate[*context.TableBulkAction[T], *context.Table[T]]()

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*BulkActionResolvable[T], *BulkActionConcrete[T], *context.Table[T]](
		resolvers.BulkActionResolver,
		func(ctx *context.Table[T], v *BulkActionResolvable[T]) (*BulkActionConcrete[T], error) {
			panelPath := ctx.GetPanelPath()
			bac := &BulkActionConcrete[T]{
				ActionRoute: v.ActionRoute,
				ButtonObj:   *v.ButtonObj.ResolveToConcrete(ctx),
				HiddenBool:  v.HiddenBool.Get(ctx),
			}
			bac.ButtonObj.AttributesMap = attributes.BulkActionAttributes(v.GetPostPath(""), panelPath)
			return bac, nil
		},
	)
}
