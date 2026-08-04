package action

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/request"
)

func RegisterGroupedRowActions[T core.Model]() {
	registerGroupedActionResolverOnce[*RowGroupedActionsResolvable[T]](func() {
		registerGroupedRowActions[T]()
	})
}

func registerGroupedRowActions[T core.Model]() {
	// Register Base Row Action Context for context
	// actions.RegisterActionResolver[*context.TableRowAction[T]]()

	bootstrap.RegisterContextFactory[*RowGroupedActionsResolvable[T], *ctxTable.TableRowAction[T]](
		resolvers.GroupedActionResolver,
		func(w http.ResponseWriter, r *http.Request, v *RowGroupedActionsResolvable[T]) (*ctxTable.TableRowAction[T], error) {
			model, _, err := driver.GetModelFromRequest[T](r, "id", v.Driver)
			if err != nil {
				logger.Assert("Could not bind model from request for Row Action")
				return nil, err
			}
			return &ctxTable.TableRowAction[T]{
				Context:      context.NewContext(r, w),
				Model:        model,
				TableRequest: request.NewTableRequestForTable(r, ""),
			}, nil
		},
	)

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*RowGroupedActionsResolvable[T], *RowGroupedActionsConcrete, *ctxTable.TableRowAction[T]](
		resolvers.GroupedActionResolver,
		func(ctx *ctxTable.TableRowAction[T], v *RowGroupedActionsResolvable[T]) (*RowGroupedActionsConcrete, error) {

			rac := &RowGroupedActionsConcrete{
				Menu:    *v.Menu.ResolveToConcrete(ctx),
				Trigger: *v.Trigger.ResolveToConcrete(ctx),
			}

			return rac, nil
		},
	)
}
