package action

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterGroupedRowActions[T any]() {
	// Register Base Row Action Context for context
	actions.RegisterActionResolver[*context.TableRowActionContext[T]]()

	bootstrap.RegisterContextFactory[*RowGroupedActionsResolvable[T], *context.TableRowActionContext[T]](
		resolvers.GroupedActionResolver,
		func(w http.ResponseWriter, r *http.Request, v *RowGroupedActionsResolvable[T]) (*context.TableRowActionContext[T], error) {
			model, err := driver.GetModelFromRequest[T](r, v.Driver)
			if err != nil {
				logger.Assert("Could not bind model from request for Row Action")
				return nil, err
			}
			return &context.TableRowActionContext[T]{
				Context: context.NewContext(r, w),
				Model:   model,
			}, nil
		},
	)

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*RowGroupedActionsResolvable[T], *RowGroupedActionsConcrete, *context.TableRowActionContext[T]](
		resolvers.GroupedActionResolver,
		func(ctx *context.TableRowActionContext[T], v *RowGroupedActionsResolvable[T]) (*RowGroupedActionsConcrete, error) {
			//panelPath := ctx.GetPanelPath()
			//modelId, err := v.Driver.GetModelId(ctx.Model)
			//if err != nil {
			//	logger.Assert("Could not get model id for Row Action")
			//	return nil, err
			//}

			rac := &RowGroupedActionsConcrete{
				Menu:    *v.Menu.ResolveToConcrete(ctx),
				Trigger: *v.Trigger.ResolveToConcrete(ctx),
			}

			return rac, nil
		},
	)
}
