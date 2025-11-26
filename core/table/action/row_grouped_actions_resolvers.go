package action

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterGroupedRowActions[T core.Model]() {
	// Register Base Row Action Context for context
	actions.RegisterActionResolver[*context.TableRowActionContext[T]]()

	bootstrap.RegisterContextFactory[*RowGroupedActionsResolvable[T], *context.TableRowActionContext[T]](
		resolvers.GroupedActionResolver,
		func(w http.ResponseWriter, r *http.Request, v *RowGroupedActionsResolvable[T]) (*context.TableRowActionContext[T], error) {
			model, _, err := driver.GetModelFromRequest[T](r, v.Driver)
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

			rac := &RowGroupedActionsConcrete{
				Menu:    *v.Menu.ResolveToConcrete(ctx),
				Trigger: *v.Trigger.ResolveToConcrete(ctx),
			}

			return rac, nil
		},
	)
}
