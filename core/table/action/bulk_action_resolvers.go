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
	actions.RegisterActionResolver[*context.TableContext[T]]()

	actions.RegisterActionResolverDisparate[*context.TableBulkActionContext[T], *context.TableContext[T]]()

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*BulkActionResolvable[T], *BulkActionConcrete[T], *context.TableContext[T]](
		resolvers.BulkActionResolver,
		func(ctx *context.TableContext[T], v *BulkActionResolvable[T]) (*BulkActionConcrete[T], error) {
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
