package action

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/contexts"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterRowActions[T any]() {
	// Register Base Row Action Context for context
	actions.RegisterActionResolver[*context.TableRowActionContext[T]]()

	bootstrap.RegisterContextFactory[*RowActionResolvable[T], *context.TableRowActionContext[T]](
		contexts.TableActionRow,
		func(w http.ResponseWriter, r *http.Request, v *RowActionResolvable[T]) (*context.TableRowActionContext[T], error) {
			model, err := driver.GetModelFromRequest[T](r, v.Driver)
			if err != nil {
				logger.Assert("Could not bind model from request for Row Action")
				return nil, err
			}
			return &context.TableRowActionContext[T]{
				Context: context.NewContext(r, w),
				Model:   *model,
			}, nil
		},
	)

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*RowActionResolvable[T], *RowActionConcrete, *context.TableRowActionContext[T]](
		resolvers.TableRowAction,
		func(ctx *context.TableRowActionContext[T], v *RowActionResolvable[T]) (*RowActionConcrete, error) {
			return &RowActionConcrete{
				ActionConcrete: *v.ActionResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Concrete -> Instance
	bootstrap.RegisterContextResolver[*RowActionConcrete, *RowActionInstance, *context.TableRowActionContext[T]](
		resolvers.TableRowAction,
		func(ctx *context.TableRowActionContext[T], v *RowActionConcrete) (*RowActionInstance, error) {
			return &RowActionInstance{}, nil
		},
	)
	//

	bootstrap.RegisterAction[*RowActionResolvable[T], *context.TableRowActionContext[T]](
		"action/whatever",
		func(ctx context.CustomContext) {

		},
	)
}
